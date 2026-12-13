package services

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/httpclient"
)

// Services holds the application's shared clients, built once at startup.
type Services struct {
	// Transcription is the whisper.cpp server of the `transcription` container
	// of docker-compose.yml, which turns speech into the text of a new todo.
	Transcription *httpclient.Client
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Transcription: httpclient.BaseURL(env.String("TRANSCRIPTION_URL", "http://127.0.0.1:8090")).
			// A short clip takes a second or two on a CPU; a long one can take longer.
			Timeout(60 * time.Second).
			EnsureSuccessful(),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
