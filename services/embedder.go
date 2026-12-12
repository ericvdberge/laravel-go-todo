// Package services holds the application's clients for other services.
package services

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/httpclient"
)

// Embedder turns text into embeddings with an OpenAI-compatible
// /v1/embeddings endpoint: the `embeddings` container of docker-compose.yml
// (Hugging Face text-embeddings-inference), or Ollama, OpenAI, etc.
// Laravel calls it when a todo's title changes and when a search runs.
type Embedder struct {
	URL   string // base URL, e.g. http://embeddings (EMBEDDING_URL)
	Model string // EMBEDDING_MODEL
	Key   string // EMBEDDING_API_KEY, for hosted providers; empty for the local container
}

type embeddingsRequest struct {
	Model string   `json:"model,omitempty"`
	Input []string `json:"input"`
}

type embeddingsResponse struct {
	Data []struct {
		Index     int       `json:"index"`
		Embedding []float32 `json:"embedding"`
	} `json:"data"`
}

func (e *Embedder) Embed(ctx context.Context, texts []string) ([]db.Vector, error) {
	if e.URL == "" {
		return nil, fmt.Errorf("embedder: EMBEDDING_URL is not set")
	}

	client := httpclient.JSON(embeddingsRequest{Model: e.Model, Input: texts})
	if e.Key != "" {
		client = client.Token(e.Key)
	}

	res, err := client.PostJSON[embeddingsResponse](ctx, strings.TrimRight(e.URL, "/")+"/v1/embeddings")
	if err != nil {
		return nil, fmt.Errorf("embedder: %w", err)
	}
	if len(res.Data) != len(texts) {
		return nil, fmt.Errorf("embedder: got %d embeddings for %d texts", len(res.Data), len(texts))
	}

	vectors := make([]db.Vector, len(texts))
	for _, d := range res.Data {
		if d.Index < 0 || d.Index >= len(texts) {
			return nil, fmt.Errorf("embedder: embedding index %d out of range", d.Index)
		}
		vectors[d.Index] = d.Embedding
	}

	return vectors, nil
}
