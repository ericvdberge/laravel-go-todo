package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/todos"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", todos.Index).Name("todos.index")
	route.Post("/todos", todos.Store).Name("todos.store")
	route.Patch("/todos/{todo}", todos.Update).Name("todos.update")
	route.Delete("/todos/{todo}", todos.Destroy).Name("todos.destroy")
	route.Delete("/todos", todos.DestroyCompleted).Name("todos.clear")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
