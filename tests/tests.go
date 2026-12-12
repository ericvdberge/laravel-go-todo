package tests

import (
	"os"
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

// New runs on an in-memory SQLite database, or on PostgreSQL when
// TEST_DATABASE_URL is set, e.g. postgres://todo:todo@127.0.0.1/todo?sslmode=disable
// (RefreshDatabase then uses todo_test_1, todo_test_2, ... beside it).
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
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}
