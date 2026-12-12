// Package search renders the search page. It finds candidates by text (a
// substring match on the title), by meaning (pgvector embeddings), or both
// (hybrid), then optionally reorders them with a cross-encoder reranker.
package search

import (
	"cmp"
	"log/slog"
	"slices"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/search"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

const (
	modeHybrid   = "hybrid"
	modeSemantic = "semantic"
	modeText     = "text"

	// limit caps the candidates found, which are all reranked and shown.
	limit = 50
	// minSimilarity is the least cosine similarity of a semantic match. Each
	// embedding model spreads its scores differently: raise it when unrelated
	// todos show up, lower it when related ones are missing.
	minSimilarity = 0.6
)

func Get(r *web.Request) *web.Response {
	params := searchGetDto{Mode: modeHybrid, Rerank: true}
	if err := r.QueryInto(&params); err != nil {
		return web.Fail(err)
	}
	terms := strings.TrimSpace(params.Q)

	props := inertia.Props{
		"q":        params.Q,
		"mode":     params.Mode,
		"rerank":   params.Rerank,
		"reranked": false,
		"results":  []models.Todo{},
		"notices":  []string{},
	}
	if terms == "" {
		return inertia.Render("Search/Index", props)
	}

	var notices []string
	todos, err := find(r, terms, params.Mode)
	if err != nil && params.Mode != modeText {
		// No embedding service, or no pgvector (SQLite): still answer, by text.
		slog.WarnContext(r, "semantic search failed, falling back to text search", "error", err)
		notices = append(notices, "Semantic search is unavailable right now (is the embeddings service running, on PostgreSQL with pgvector?), so these are text matches.")
		todos, err = find(r, terms, modeText)
	}
	if err != nil {
		return web.Fail(err)
	}

	if reranker := services.From(r).Reranker; params.Rerank && reranker.Enabled() && len(todos) > 0 {
		if err := rerank(r, reranker, terms, todos); err != nil {
			slog.WarnContext(r, "reranking failed, keeping the search's order", "error", err)
			notices = append(notices, "The reranker is unavailable right now, so results are in the search's own order.")
		} else {
			props["reranked"] = true
		}
	}

	props["results"] = todos
	if notices != nil {
		props["notices"] = notices
	}

	return inertia.Render("Search/Index", props)
}

// find returns the candidates for terms, best first, as mode ranks them.
func find(r *web.Request, terms, mode string) ([]models.Todo, error) {
	query := search.Query[models.Todo](terms).Limit(limit)
	switch mode {
	case modeSemantic:
		query = query.Semantic().MinSimilarity(minSimilarity)
	case modeHybrid:
		query = query.Hybrid().MinSimilarity(minSimilarity)
	}

	return query.Get(r)
}

// rerank sorts todos in place by the reranker's score of each title for
// terms, best first. Ties keep the search's order.
func rerank(r *web.Request, reranker *services.Reranker, terms string, todos []models.Todo) error {
	titles := make([]string, len(todos))
	for i, todo := range todos {
		titles[i] = todo.Title
	}
	scores, err := reranker.Rerank(r, terms, titles)
	if err != nil {
		return err
	}

	score := make(map[int64]float64, len(todos))
	for i, todo := range todos {
		score[todo.ID] = scores[i]
	}
	slices.SortStableFunc(todos, func(a, b models.Todo) int {
		return cmp.Compare(score[b.ID], score[a.ID])
	})

	return nil
}
