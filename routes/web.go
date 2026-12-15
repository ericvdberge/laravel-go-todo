package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/search"
	"app/handlers/stats"
	"app/handlers/todos"
	"app/handlers/voice"
	"app/handlers/voice/plans"
	"app/handlers/voice/transcriptions"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", todos.Get).Name("todos.get")
	route.Post("/todos", todos.Post).Name("todos.post")
	route.Patch("/todos/{todo}", todos.Patch).Name("todos.patch")
	route.Delete("/todos/{todo}", todos.Delete).Name("todos.delete")
	route.Delete("/todos", todos.DeleteCompleted).Name("todos.delete-completed")

	route.Post("/voice", voice.Post).Name("voice.post")
	route.Post("/voice/plans", plans.Post).Name("voice.plans.post")
	route.Post("/voice/transcriptions", transcriptions.Post).Name("voice.transcriptions.post")

	route.Get("/search", search.Get).Name("search.get")
	route.Get("/stats", stats.Get).Name("stats.get")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
