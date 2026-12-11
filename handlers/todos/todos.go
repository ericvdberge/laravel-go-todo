// Package todos holds the todo handlers: Inertia pages for the Vue frontend
// (web routes) and a small JSON API (api routes) over the same model.
package todos

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// StoreTodo is the input for creating a todo.
type StoreTodo struct {
	Title string `json:"title"`
}

func (f *StoreTodo) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
	)
}

// UpdateTodo is the input for a partial update: only the fields sent change.
type UpdateTodo struct {
	Title     validation.Sometimes[string] `json:"title"`
	Completed validation.Sometimes[bool]   `json:"completed"`
}

func (f *UpdateTodo) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
	)
}

func all(r *web.Request) ([]models.Todo, error) {
	return model.Query[models.Todo]().OrderBy("completed").Latest("id").Get(r)
}

// --- Inertia (web) ---------------------------------------------------------

func Index(r *web.Request) *web.Response {
	todos, err := all(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Todos/Index", inertia.Props{"todos": todos})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreTodo]()
	if err != nil {
		return web.Fail(err)
	}

	todo := models.Todo{Title: form.Title}
	if err := model.Create(r, &todo); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	if _, err := update(r); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	if err := destroy(r); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func ClearCompleted(r *web.Request) *web.Response {
	if _, err := model.Query[models.Todo]().WhereEq("completed", true).Delete(r); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// --- JSON API --------------------------------------------------------------

func APIIndex(r *web.Request) *web.Response {
	todos, err := all(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(todos)
}

func APIStore(r *web.Request) *web.Response {
	form, err := r.Validate[StoreTodo]()
	if err != nil {
		return web.Fail(err)
	}

	todo := models.Todo{Title: form.Title}
	if err := model.Create(r, &todo); err != nil {
		return web.Fail(err)
	}

	return web.Created(todo)
}

func APIShow(r *web.Request) *web.Response {
	todo, err := model.FromRoute[models.Todo](r, "todo")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(todo)
}

func APIUpdate(r *web.Request) *web.Response {
	todo, err := update(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(todo)
}

func APIDestroy(r *web.Request) *web.Response {
	if err := destroy(r); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// --- shared ----------------------------------------------------------------

func update(r *web.Request) (models.Todo, error) {
	todo, err := model.FromRoute[models.Todo](r, "todo")
	if err != nil {
		return todo, err
	}

	form, err := r.Validate[UpdateTodo]()
	if err != nil {
		return todo, err
	}

	err = model.Update(r, &todo, db.Values{
		"title":     form.Title,
		"completed": form.Completed,
	})

	return todo, err
}

func destroy(r *web.Request) error {
	todo, err := model.FromRoute[models.Todo](r, "todo")
	if err != nil {
		return err
	}

	return model.Delete(r, &todo)
}
