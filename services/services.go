package services

import (
	"context"
	"fmt"
	"strconv"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

// Services holds the clients that handlers use. (The Embedder isn't here:
// Laravel's search package calls it, so it's set in bootstrap.Options.)
type Services struct {
	Reranker *Reranker
	// MinSimilarity is the least cosine similarity of a semantic match
	// (SEARCH_MIN_SIMILARITY). Each embedding model spreads its scores
	// differently: raise it when unrelated todos show up, lower it when
	// related ones are missing.
	MinSimilarity float64
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Reranker:      &Reranker{URL: env.String("RERANK_URL", "")},
		MinSimilarity: env.Value("SEARCH_MIN_SIMILARITY", 0.6, parseSimilarity),
	}
}

func parseSimilarity(s string) (float64, error) {
	f, err := strconv.ParseFloat(s, 64)
	if err == nil && (f < 0 || f > 1) {
		err = fmt.Errorf("a cosine similarity is from 0 to 1, not %v", f)
	}

	return f, err
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
