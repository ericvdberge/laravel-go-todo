// Package todos holds the JSON API handlers for todos, served under /api.
package todos

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/requests"
)

func Index(r *web.Request) *web.Response {
	todos, err := model.Query[models.Todo]().Scope(models.Ordered).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(todos)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[requests.StoreTodo]()
	if err != nil {
		return web.Fail(err)
	}

	todo := models.Todo{Title: form.Title}
	if err := model.Create(r, &todo); err != nil {
		return web.Fail(err)
	}

	return web.Created(todo)
}

func Show(r *web.Request) *web.Response {
	todo, err := model.FromRoute[models.Todo](r, "todo")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(todo)
}

func Update(r *web.Request) *web.Response {
	todo, err := model.FromRoute[models.Todo](r, "todo")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[requests.UpdateTodo]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &todo, db.Values{"title": form.Title, "completed": form.Completed}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(todo)
}

func Destroy(r *web.Request) *web.Response {
	todo, err := model.FromRoute[models.Todo](r, "todo")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &todo); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
