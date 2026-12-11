// Package todos holds the web handlers behind the Vue page: they render it
// with Inertia, and redirect back to it after each change.
package todos

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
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

	return inertia.Render("Todos/Index", inertia.Props{"todos": todos})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[requests.StoreTodo]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Create(r, &models.Todo{Title: form.Title}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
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

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	todo, err := model.FromRoute[models.Todo](r, "todo")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &todo); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func DestroyCompleted(r *web.Request) *web.Response {
	if _, err := model.Query[models.Todo]().Scope(models.Completed).Delete(r); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
