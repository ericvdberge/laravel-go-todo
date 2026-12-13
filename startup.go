package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/openai/openai-go/v3"
	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/search"

	"app/bootstrap"
	"app/models"
	"app/services"
)

// keyLine matches a .env line that sets a non-empty APP_KEY.
var keyLine = regexp.MustCompile(`(?m)^APP_KEY=\S`)

// ensureAppKey makes sure the app has an encryption key before it boots, so a
// fresh clone runs without a manual `key:generate`:
//
//   - APP_KEY in the environment always wins.
//   - With APP_KEY_FILE (Docker), the key is read from that file, which is
//     created with a new random key the first time. Keep it on a volume, or
//     every restart signs everyone out.
//   - Otherwise (`go run .`), `key:generate` writes a key into .env, creating
//     .env from .env.example if needed.
func ensureAppKey() error {
	if os.Getenv("APP_KEY") != "" || (len(os.Args) > 1 && os.Args[1] == "key:generate") {
		return nil
	}

	if file := os.Getenv("APP_KEY_FILE"); file != "" {
		key, err := os.ReadFile(file)
		if errors.Is(err, fs.ErrNotExist) {
			key = []byte(crypt.GenerateKey(crypt.AES256CBC))
			err = os.WriteFile(file, key, 0o600)
		}
		if err != nil {
			return fmt.Errorf("APP_KEY_FILE %s: %w", file, err)
		}

		return os.Setenv("APP_KEY", strings.TrimSpace(string(key)))
	}

	env, err := os.ReadFile(".env")
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if keyLine.Match(env) {
		return nil
	}

	return call("key:generate")
}

// prepare readies the database before the server starts, for a container
// that has no shell to run `./app migrate && ./app db:seed && ./app`:
// MIGRATE_ON_START runs pending migrations, and SEED_ON_START adds the sample
// todos when the table is empty.
func prepare() error {
	if os.Getenv("MIGRATE_ON_START") == "true" {
		if err := call("migrate", "--force"); err != nil {
			return err
		}
	}

	if os.Getenv("SEED_ON_START") != "true" {
		return nil
	}

	return withApp(func(ctx context.Context, app *laravel.App) error {
		count, err := model.Query[models.Todo]().Count(ctx)
		if err != nil || count > 0 {
			return err
		}

		return app.Seed(ctx)
	})
}

// embedInBackground embeds every todo that has no embedding yet, such as the
// seeded ones when the model wasn't up at the time. The embedding model may
// still be downloading on a first start, so it retries until it succeeds.
func embedInBackground() {
	if os.Getenv("EMBED_ON_START") != "true" {
		return
	}

	go func() {
		for attempt := 0; ; attempt++ {
			err := withApp(func(ctx context.Context, _ *laravel.App) error {
				if db.From(ctx).Dialect() == db.SQLite {
					return nil // SQLite can't store vectors
				}

				// The model has no embedding field, so find the rows on the table.
				ids, err := db.Table("todos").WhereNull("embedding").Pluck[int64](ctx, "id")
				if err != nil || len(ids) == 0 {
					return err
				}

				return search.Sync(ctx, model.Query[models.Todo]().WhereIn("id", ids))
			})
			if err == nil {
				return
			}
			if attempt%12 == 0 { // every minute or so, not every try
				slog.Warn("todos aren't embedded yet; retrying until the embedding model is up", "error", err)
			}
			time.Sleep(5 * time.Second)
		}
	}()
}

// installTranscriptionModelInBackground has the `transcription` container
// (speaches) download its speech-to-text model, which it only does when asked.
// The container may still be starting (or the download may fail), so it
// retries until it succeeds; it's quick when the model is already there.
func installTranscriptionModelInBackground() {
	if os.Getenv("INSTALL_TRANSCRIPTION_MODEL_ON_START") != "true" {
		return
	}

	go func() {
		for attempt := 0; ; attempt++ {
			var apiErr *openai.Error
			err := withApp(func(ctx context.Context, _ *laravel.App) error {
				return services.From(ctx).Transcriber.Install(ctx)
			})
			switch {
			case err == nil:
				return
			case errors.As(err, &apiErr) && apiErr.StatusCode < 500:
				// It answered, but won't: an unknown model, or OpenAI, which needs no install.
				slog.Warn("the transcription model can't be installed", "model", os.Getenv("TRANSCRIPTION_MODEL"), "error", err)
				return
			}
			if attempt%12 == 0 {
				slog.Warn("the transcription model isn't installed yet; retrying until the transcription service is up", "error", err)
			}
			time.Sleep(5 * time.Second)
		}
	}()
}

// call runs an artisan-style command, as `go run . <args>` would.
func call(args ...string) error {
	return withApp(func(ctx context.Context, app *laravel.App) error {
		return app.Call(ctx, console.New(nil, os.Stdout, os.Stderr), args...)
	})
}

// withApp boots a short-lived app for fn and closes it afterwards.
func withApp(fn func(ctx context.Context, app *laravel.App) error) error {
	app, err := laravel.New(bootstrap.Options())
	if err != nil {
		return err
	}
	defer app.Close()

	return fn(app.Context(context.Background()), app)
}
