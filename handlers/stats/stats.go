// Package stats renders a second Inertia page, reached from the todo page
// with <Link>, so navigation between pages happens without a full reload.
package stats

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Get(r *web.Request) *web.Response {
	total, err := model.Query[models.Todo]().Count(r)
	if err != nil {
		return web.Fail(err)
	}

	completed, err := model.Query[models.Todo]().Scope(models.Completed).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Stats/Index", inertia.Props{
		"total":     total,
		"completed": completed,
		"remaining": total - completed,
	})
}
