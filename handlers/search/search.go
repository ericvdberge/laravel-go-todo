// Package search renders the search page: text search (a substring match on
// the title), semantic search (by meaning, through pgvector embeddings), or
// hybrid, which fuses both rankings.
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
	// todos show up, lower it when related ones are missing.
	minSimilarity = 0.6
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
		"notice":  nil,
	}
	if terms == "" {
		return inertia.Render("Search/Index", props)
	}

	query := search.Query[models.Todo](terms).Limit(limit)
	if params.Mode == modeText {
		todos, err := query.Get(r)
		if err != nil {
			return web.Fail(err)
		}
		props["results"] = todos

		return inertia.Render("Search/Index", props)
	}

	if params.Mode == modeSemantic {
		query = query.Semantic()
	} else {
		query = query.Hybrid()
	}
	todos, err := query.MinSimilarity(minSimilarity).Get(r)
	if err != nil {
		// No embedding service, or no pgvector (SQLite): still answer, by text.
		slog.WarnContext(r, "semantic search failed, falling back to text search", "error", err)
		if todos, err = search.Query[models.Todo](terms).Limit(limit).Get(r); err != nil {
			return web.Fail(err)
		}
		props["notice"] = "Semantic search is unavailable right now (is the embeddings service running, on PostgreSQL with pgvector?), so these are text matches."
	}
	props["results"] = todos

	return inertia.Render("Search/Index", props)
}
