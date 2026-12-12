package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

// Services holds the clients that handlers use. (The Embedder isn't here:
// Laravel's search package calls it, so it's set in bootstrap.Options.)
type Services struct {
	Reranker *Reranker
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Reranker: &Reranker{URL: env.String("RERANK_URL", "")},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
