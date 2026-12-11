package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/todos"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/todos", todos.APIIndex)
	route.Post("/todos", todos.APIStore)
	route.Get("/todos/{todo}", todos.APIShow)
	route.Patch("/todos/{todo}", todos.APIUpdate)
	route.Delete("/todos/{todo}", todos.APIDestroy)
}
