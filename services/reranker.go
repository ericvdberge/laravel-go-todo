package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/httpclient"
)

// Reranker scores how well each text answers a query with a cross-encoder
// model, through text-embeddings-inference's POST /rerank: the `reranker`
// container of docker-compose.yml. Unlike an embedding, a cross-encoder reads
// the query and the text together, so it ranks better, but needs a call per
// search, so the search page only reranks the candidates it already found.
type Reranker struct {
	URL string // base URL, e.g. http://reranker (RERANK_URL); empty turns reranking off
}

// Enabled reports whether a reranker is configured.
func (r *Reranker) Enabled() bool {
	return r != nil && r.URL != ""
}

type rerankRequest struct {
	Query    string   `json:"query"`
	Texts    []string `json:"texts"`
	Truncate bool     `json:"truncate"`
}

type rerankHit struct {
	Index int     `json:"index"`
	Score float64 `json:"score"`
}

// Rerank returns the score of each of texts for query, from 0 (unrelated) to
// 1, in the order of texts.
func (r *Reranker) Rerank(ctx context.Context, query string, texts []string) ([]float64, error) {
	if !r.Enabled() {
		return nil, errors.New("reranker: RERANK_URL is not set")
	}
	if len(texts) == 0 {
		return nil, nil
	}

	hits, err := httpclient.JSON(rerankRequest{Query: query, Texts: texts, Truncate: true}).
		PostJSON[[]rerankHit](ctx, strings.TrimRight(r.URL, "/")+"/rerank")
	if err != nil {
		return nil, fmt.Errorf("reranker: %w", err)
	}
	if len(hits) != len(texts) {
		return nil, fmt.Errorf("reranker: got %d scores for %d texts", len(hits), len(texts))
	}

	scores := make([]float64, len(texts))
	for _, h := range hits {
		if h.Index < 0 || h.Index >= len(texts) {
			return nil, fmt.Errorf("reranker: score index %d out of range", h.Index)
		}
		scores[h.Index] = h.Score
	}

	return scores, nil
}
