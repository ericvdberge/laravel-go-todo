package tests

import (
	"os"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

// New runs on an in-memory SQLite database, or on PostgreSQL when
// TEST_DATABASE_URL is set, e.g. postgres://todo:todo@127.0.0.1/todo?sslmode=disable
// (RefreshDatabase then uses todo_test_1, todo_test_2, ... beside it; semantic
// search needs PostgreSQL with pgvector). Embeddings come from a fake embedder.
func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "sqlite::memory:"
	}

	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":           "testing",
			"APP_DEBUG":         "true",
			"DATABASE_URL":      databaseURL,
			"OTEL_SDK_DISABLED": "true",
			"SESSION_DRIVER":    "memory",
			"CACHE_STORE":       "memory",
			"QUEUE_CONNECTION":  "sync",
			"SEARCH_ENGINE":     "database",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	options := bootstrap.Options()
	options.SearchEmbedder = fakeEmbedder{}

	return laraveltest.New(t, options, with...)
}

// OnPostgres reports whether the tests run on PostgreSQL, where pgvector is.
func OnPostgres() bool {
	return strings.HasPrefix(os.Getenv("TEST_DATABASE_URL"), "postgres")
}
