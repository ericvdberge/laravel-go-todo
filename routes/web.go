package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/search"
	"app/handlers/stats"
	"app/handlers/todos"
	"app/handlers/transcriptions"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", todos.Get).Name("todos.get")
	route.Post("/todos", todos.Post).Name("todos.post")
	route.Patch("/todos/{todo}", todos.Patch).Name("todos.patch")
	route.Delete("/todos/{todo}", todos.Delete).Name("todos.delete")
	route.Delete("/todos", todos.DeleteCompleted).Name("todos.delete-completed")

	route.Get("/search", search.Get).Name("search.get")
	route.Get("/stats", stats.Get).Name("stats.get")

	route.Post("/transcriptions", transcriptions.Post).Name("transcriptions.post")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
