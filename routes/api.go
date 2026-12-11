package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/todos"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Get("/todos", todos.APIIndex)
	route.Post("/todos", todos.APIStore)
	route.Get("/todos/{todo}", todos.APIShow)
	route.Patch("/todos/{todo}", todos.APIUpdate)
	route.Delete("/todos/{todo}", todos.APIDestroy)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
