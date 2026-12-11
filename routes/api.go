package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/api/todos"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/todos", todos.Index)
	route.Post("/todos", todos.Store)
	route.Get("/todos/{todo}", todos.Show)
	route.Patch("/todos/{todo}", todos.Update)
	route.Delete("/todos/{todo}", todos.Destroy)
}
