package services

import (
	"context"
	"time"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/httpclient"
)

// Services are the application's own clients, built once at startup.
type Services struct {
	// Assistant turns spoken commands into tool calls.
	Assistant ToolCaller
	// Plans keeps the assistant's answers for a little while, keyed by what
	// was said, so a command planned while the user was still talking is
	// carried out without asking the model again.
	Plans *Memo[ToolCall]
	// Speech turns recorded speech into text, for browsers whose own speech
	// recognition is missing or can't reach its service.
	Speech *Speech
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Assistant: &Assistant{
			Client: openai.NewClient(
				option.WithBaseURL(env.String("ASSISTANT_URL", "http://127.0.0.1:8082/v1")),
				option.WithAPIKey(env.String("ASSISTANT_API_KEY", "")),
				option.WithMaxRetries(0),
			),
			// llama.cpp serves the model it was started with, whatever this says.
			Model: env.String("ASSISTANT_MODEL", "unsloth/Qwen3-1.7B-GGUF:Q4_0"),
		},
		Plans: NewMemo[ToolCall](30 * time.Second),
		Speech: &Speech{
			Client: httpclient.BaseURL(env.String("SPEECH_URL", "http://127.0.0.1:8084/v1")).
				AcceptJSON().
				EnsureSuccessful().
				Timeout(30 * time.Second),
		},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
