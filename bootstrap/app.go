package bootstrap

import (
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/search"
	"go.laravel.com/web"

	"app/database/migrations"
	"app/database/seeders"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	// Filled in from the environment by Configure, which runs before any embedding.
	embedder := &services.Embedder{}

	return laravel.Options{
		Routes: laravel.Routes{
			Web:    routes.Web,
			Health: "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(inertia.Middleware{ErrorPage: "Error"}, web.MiddlewareFunc(skipEmbeddingsOnSQLite))
		},
		Configure: func(cfg *config.Config, env *config.Env) {
			embedder.Client = openai.NewClient(
				option.WithBaseURL(env.String("EMBEDDING_URL", "http://127.0.0.1:8080/v1")),
				option.WithAPIKey(env.String("EMBEDDING_API_KEY", "")),
				option.WithMaxRetries(0), // when it's down, search falls back to text at once
			)
			embedder.Model = env.String("EMBEDDING_MODEL", "sentence-transformers/paraphrase-multilingual-MiniLM-L12-v2")
		},
		Views:    resources.Views,
		Services: laravel.BuildServices(services.New),

		// The DATABASE_URL scheme picks the driver: sqlite: or postgres://.
		Drivers:    []db.Driver{sqlite.Driver, postgres.Driver},
		Migrations: migrations.All,
		Seeders:    seeders.All,

		Searchable:     []any{models.Todo{}},
		SearchEmbedder: embedder,
	}
}

// skipEmbeddingsOnSQLite stops Laravel from embedding saved todos on SQLite,
// which can't store vectors (nor search them: the search page falls back to
// text there), so each write doesn't call the embedder and log a failed sync.
func skipEmbeddingsOnSQLite(r *web.Request, next web.Next) *web.Response {
	if db.From(r).Dialect() == db.SQLite {
		return next(r.WithContext(search.Muted(r)))
	}

	return next(r)
}
