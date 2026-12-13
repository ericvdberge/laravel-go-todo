package services

import (
	"context"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	laravel "go.laravel.com"
	"go.laravel.com/config"
)

// DefaultTranscriptionModel is multilingual (Dutch, English and ~100 more), and
// small enough for a CPU: about a second for a short clip.
const DefaultTranscriptionModel = "Systran/faster-whisper-base"

// Services holds the application's shared clients, built once at startup.
type Services struct {
	Transcriber *Transcriber
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Transcriber: &Transcriber{
			Client: openai.NewClient(
				option.WithBaseURL(env.String("TRANSCRIPTION_URL", "http://127.0.0.1:8090/v1")),
				option.WithAPIKey(env.String("TRANSCRIPTION_API_KEY", "")),
				option.WithMaxRetries(0), // when it's down, the page says so at once
			),
			Model: env.String("TRANSCRIPTION_MODEL", DefaultTranscriptionModel),
		},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
