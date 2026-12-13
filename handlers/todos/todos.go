// Package todos holds the handlers behind the Vue page. Get renders it
// with Inertia; every change redirects back. The page updates its todos
// optimistically, so after a change it reloads only the counts.
package todos

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// pageSize is how many todos each infinite-scroll page holds.
const pageSize = 20

// Get renders the first page of todos for the chosen filter. Inertia's
// <InfiniteScroll> asks for only the todos prop, with a cursor, to load the
// pages after it, so the counts are computed only on full page loads.
//
// MatchOn("data.id") lets a loaded page replace a todo the list already holds:
// a todo the page has just ticked stays where it was, so when its new place in
// the order (open first) comes up in a later page, it isn't listed twice.
func Get(r *web.Request) *web.Response {
	query := todoGetDto{Filter: filterAll}
	if err := r.QueryInto(&query); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Todos/Index", inertia.Props{
		"filter": query.Filter,
		"todos": inertia.Scroll(func(ctx context.Context) (any, error) {
			return model.Query[models.Todo]().
				Scope(filtered(query.Filter)).
				Scope(models.Ordered).
				CursorPaginate(ctx, r.Page(pageSize))
		}).MatchOn("data.id"),
		"counts": countTodos,
	})
}

// filtered narrows the todos to those the filter shows.
func filtered(filter string) func(*model.Builder[models.Todo]) *model.Builder[models.Todo] {
	return func(q *model.Builder[models.Todo]) *model.Builder[models.Todo] {
		switch filter {
		case filterActive:
			return q.WhereEq("completed", false)
		case filterCompleted:
			return q.Scope(models.Completed)
		default:
			return q
		}
	}
}

type todoCounts struct {
	Total     int `json:"total"`
	Remaining int `json:"remaining"`
	Completed int `json:"completed"`
}

// countTodos counts every todo, whatever the filter, for the footer.
func countTodos(ctx context.Context) (todoCounts, error) {
	total, err := model.Query[models.Todo]().Count(ctx)
	if err != nil {
		return todoCounts{}, err
	}

	completed, err := model.Query[models.Todo]().Scope(models.Completed).Count(ctx)
	if err != nil {
		return todoCounts{}, err
	}

	return todoCounts{Total: total, Remaining: total - completed, Completed: completed}, nil
}

func Post(r *web.Request) *web.Response {
	form, err := r.Validate[todoPostDto]()
	if err != nil {
		return web.Fail(err)
	}

	todo := models.Todo{Title: form.Title}
	if err := model.Create(r, &todo); err != nil {
		return web.Fail(err)
	}

	// The page shows the new todo before the server answers; this gives it the
	// todo's id, so it can be ticked, renamed or deleted.
	inertia.Flash(r, "created", todo)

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
