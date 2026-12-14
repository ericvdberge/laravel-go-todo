package services

import (
	"context"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	laravel "go.laravel.com"
	"go.laravel.com/config"
)

// Services are the application's own clients, built once at startup.
type Services struct {
	// Assistant turns spoken commands into tool calls.
	Assistant ToolCaller
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Assistant: &Assistant{
			Client: openai.NewClient(
				option.WithBaseURL(env.String("ASSISTANT_URL", "http://127.0.0.1:8082/v1")),
				option.WithAPIKey(env.String("ASSISTANT_API_KEY", "")),
				option.WithMaxRetries(0),
			),
			Model: env.String("ASSISTANT_MODEL", "qwen3-4b-instruct-2507"),
		},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
