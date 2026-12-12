// Package services holds the application's clients for other services.
package services

import (
	"context"

	"github.com/openai/openai-go/v3"
	"go.laravel.com/db"
)

// Embedder embeds text through any OpenAI-compatible embeddings API: the
// `embeddings` container of docker-compose.yml, Ollama, or OpenAI itself.
// Laravel calls it when a todo's title changes and when a search runs.
type Embedder struct {
	Client openai.Client
	Model  string
}

func (e *Embedder) Embed(ctx context.Context, texts []string) ([]db.Vector, error) {
	res, err := e.Client.Embeddings.New(ctx, openai.EmbeddingNewParams{
		Model: e.Model,
		Input: openai.EmbeddingNewParamsInputUnion{OfArrayOfStrings: texts},
	})
	if err != nil {
		return nil, err
	}

	vectors := make([]db.Vector, len(res.Data))
	for i, d := range res.Data {
		vectors[i] = make(db.Vector, len(d.Embedding))
		for j, x := range d.Embedding {
			vectors[i][j] = float32(x)
		}
	}

	return vectors, nil
}
