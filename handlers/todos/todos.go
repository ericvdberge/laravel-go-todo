// Package todos holds the handlers behind the Vue page. Get renders it
// with Inertia; every change redirects back, so Inertia reloads its props.
package todos

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Get(r *web.Request) *web.Response {
	todos, err := model.Query[models.Todo]().Scope(models.Ordered).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Todos/Index", inertia.Props{"todos": todos})
}

func Post(r *web.Request) *web.Response {
	form, err := r.Validate[todoPostDto]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Create(r, &models.Todo{Title: form.Title}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Patch(r *web.Request) *web.Response {
	todo, err := model.FromRoute[models.Todo](r, "todo")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[todoPatchDto]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &todo, db.Values{"title": form.Title, "completed": form.Completed}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Delete(r *web.Request) *web.Response {
	todo, err := model.FromRoute[models.Todo](r, "todo")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &todo); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func DeleteCompleted(r *web.Request) *web.Response {
	if _, err := model.Query[models.Todo]().Scope(models.Completed).Delete(r); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
