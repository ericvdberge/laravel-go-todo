package services

import (
	"context"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	laravel "go.laravel.com"
	"go.laravel.com/config"
)

// DefaultTranscriptionModel is NVIDIA's Parakeet TDT 0.6B v3 (25 European
// languages, Dutch and English among them) as ONNX, which speaches serves. On
// a laptop CPU it transcribes a short clip in about a quarter of a second.
const DefaultTranscriptionModel = "istupakov/parakeet-tdt-0.6b-v3-onnx"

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
