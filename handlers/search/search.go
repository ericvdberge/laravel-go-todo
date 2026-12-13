// Package search renders the search page. It finds todos by text (a substring
// match on the title), by meaning (pgvector embeddings), or both (hybrid).
package search

import (
	"context"
	"log/slog"
	"strings"
	"sync"

	"go.laravel.com/inertia"
	"go.laravel.com/pagination"
	"go.laravel.com/search"
	"go.laravel.com/web"

	"app/models"
)

const (
	modeHybrid   = "hybrid"
	modeSemantic = "semantic"
	modeText     = "text"

	// pageSize is how many results each infinite-scroll page holds.
	pageSize = 20
	// minSimilarity is the least cosine similarity of a semantic match. Each
	// embedding model spreads its scores differently: raise it when unrelated
	// todos show up, lower it when related ones are missing. For
	// paraphrase-multilingual-MiniLM-L12-v2, related titles mostly score 0.5
	// and up, unrelated ones mostly below (bge-small-en-v1.5 needed 0.6).
	minSimilarity = 0.5
)

const fallbackNotice = "Semantic search is unavailable right now (is the embeddings service running, on PostgreSQL with pgvector?), so these are text matches."

// Get renders the search page. The results are an infinite-scroll prop: the
// page asks for the next page of results, and only for them, ahead of the
// visitor reaching the end. The search runs only for a response that holds
// the results or the notices, so a write on the page that reloads neither
// doesn't search again.
func Get(r *web.Request) *web.Response {
	params := searchGetDto{Mode: modeHybrid}
	if err := r.QueryInto(&params); err != nil {
		return web.Fail(err)
	}
	terms := strings.TrimSpace(params.Q)
	page := r.Page(pageSize)

	// One search answers both props.
	run := sync.OnceValues(func() (found, error) {
		return find(r, terms, params.Mode, page)
	})

	return inertia.Render("Search/Index", inertia.Props{
		"q":    params.Q,
		"mode": params.Mode,
		"results": inertia.Scroll(func(context.Context) (any, error) {
			f, err := run()
			return f.results, err
		}).MatchOn("data.id"),
		"notices": func(context.Context) ([]string, error) {
			f, err := run()
			return f.notices, err
		},
	})
}

// found is one page of results, and what the page should tell the visitor
// about them.
type found struct {
	results *pagination.SimplePaginator[models.Todo]
	notices []string
}

// find returns one page of the todos that match terms, best first, as mode
// ranks them. Without an embeddings service or pgvector (SQLite), a semantic
// or hybrid search still answers, by text.
func find(r *web.Request, terms, mode string, page pagination.Page) (found, error) {
	if terms == "" {
		return found{results: pagination.NewSimple([]models.Todo{}, page), notices: []string{}}, nil
	}

	results, err := query(terms, mode).SimplePaginate(r, page)
	if err == nil || mode == modeText {
		return found{results: results, notices: []string{}}, err
	}

	slog.WarnContext(r, "semantic search failed, falling back to text search", "error", err)
	results, err = query(terms, modeText).SimplePaginate(r, page)

	return found{results: results, notices: []string{fallbackNotice}}, err
}

func query(terms, mode string) *search.Builder[models.Todo] {
	q := search.Query[models.Todo](terms)
	switch mode {
	case modeSemantic:
		return q.Semantic().MinSimilarity(minSimilarity)
	case modeHybrid:
		return q.Hybrid().MinSimilarity(minSimilarity)
	default:
		return q
	}
}
