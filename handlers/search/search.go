// Package search renders the search page. It finds todos by text (a substring
// match on the title), by meaning (pgvector embeddings), or both (hybrid).
package search

import (
	"log/slog"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/search"
	"go.laravel.com/web"

	"app/models"
)

const (
	modeHybrid   = "hybrid"
	modeSemantic = "semantic"
	modeText     = "text"

	// limit caps the results shown.
	limit = 50
	// minSimilarity is the least cosine similarity of a semantic match. Each
	// embedding model spreads its scores differently: raise it when unrelated
	// todos show up, lower it when related ones are missing. For
	// paraphrase-multilingual-MiniLM-L12-v2, related titles mostly score 0.5
	// and up, unrelated ones mostly below (bge-small-en-v1.5 needed 0.6).
	minSimilarity = 0.5
)

func Get(r *web.Request) *web.Response {
	params := searchGetDto{Mode: modeHybrid}
	if err := r.QueryInto(&params); err != nil {
		return web.Fail(err)
	}
	terms := strings.TrimSpace(params.Q)

	props := inertia.Props{
		"q":       params.Q,
		"mode":    params.Mode,
		"results": []models.Todo{},
		"notices": []string{},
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
