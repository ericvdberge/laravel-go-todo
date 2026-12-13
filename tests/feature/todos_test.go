package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/search"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
)

func TestTheTodoPageRenders(t *testing.T) {
	client := tests.New(t)
	create(t, client, &models.Todo{Title: "Try Laravel Go"})

	client.Get("/").AssertOK().AssertInertia("Todos/Index")
}

func TestTodosArePagedForInfiniteScroll(t *testing.T) {
	client := tests.New(t)
	for i := 1; i <= 25; i++ {
		create(t, client, &models.Todo{Title: fmt.Sprintf("todo %d", i)})
	}

	var next string
	client.Get("/").AssertOK().AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("todos.data", 20).
			Equals("todos.data.0.title", "todo 25").
			Equals("counts.total", 25).
			Where("todos.next_page_url", func(u string) bool { next = u; return u != "" }).
			Etc()
	})

	page, err := url.Parse(next)
	if err != nil {
		t.Fatal(err)
	}
	client.Get(page.RequestURI()).AssertOK().AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("todos.data", 5).
			Equals("todos.data.0.title", "todo 5").
			Equals("todos.next_page_url", nil).
			Etc()
	})
}

func TestTheFilterNarrowsTheTodosButNotTheCounts(t *testing.T) {
	client := tests.New(t)
	create(t, client, &models.Todo{Title: "done", Completed: true})
	create(t, client, &models.Todo{Title: "open"})

	client.Get("/?filter=completed").AssertOK().AssertInertiaMatches(func(props *webtest.JSON) {
		props.Equals("filter", "completed").
			Count("todos.data", 1).
			Equals("todos.data.0.title", "done").
			Equals("counts", map[string]int{"total": 2, "remaining": 1, "completed": 1}).
			Etc()
	})

	client.Get("/?filter=active").AssertOK().AssertProp("todos.data.0.title", "open").AssertPropMissing("todos.data.1")
	client.Get("/?filter=bogus").AssertOK().AssertProp("filter", "all").AssertProp("todos.data.0.title", "open")
}

func TestATodoCanBeCreatedFromTheWebForm(t *testing.T) {
	client := tests.New(t)

	// The page showed the todo before the server answered; the flash on the
	// page the redirect leads to gives it its id.
	created := client.From("/").Post("/todos", url.Values{"title": {"Buy milk"}}).
		AssertRedirect("/").
		AssertFlash("created.title", "Buy milk").
		Flash[models.Todo]("created")
	client.AssertDatabaseHas("todos", map[string]any{"id": created.ID, "title": "Buy milk", "completed": false})
}

func TestATodoNeedsATitle(t *testing.T) {
	client := tests.New(t)

	client.From("/").Post("/todos", url.Values{"title": {""}}).AssertInvalid("title")
	client.AssertDatabaseCount("todos", 0)
}

func TestATodoCanBeCompletedAndRenamed(t *testing.T) {
	client := tests.New(t)
	todo := &models.Todo{Title: "Old"}
	create(t, client, todo)

	client.From("/").Patch(path(todo), url.Values{"completed": {"true"}}).AssertRedirect("/")
	client.AssertDatabaseHas("todos", map[string]any{"title": "Old", "completed": true})

	client.From("/").Patch(path(todo), url.Values{"title": {"New"}}).AssertRedirect("/")
	client.AssertDatabaseHas("todos", map[string]any{"title": "New", "completed": true})
}

func TestATodoCanBeDeleted(t *testing.T) {
	client := tests.New(t)
	todo := &models.Todo{Title: "Gone soon"}
	create(t, client, todo)

	client.From("/").Delete(path(todo)).AssertRedirect("/")
	client.AssertDatabaseCount("todos", 0)
	client.From("/").Delete(path(todo)).AssertNotFound()
}

func TestCompletedTodosCanBeCleared(t *testing.T) {
	client := tests.New(t)
	create(t, client, &models.Todo{Title: "done", Completed: true})
	create(t, client, &models.Todo{Title: "open"})

	client.From("/").Delete("/todos").AssertRedirect("/")
	client.AssertDatabaseCount("todos", 1)
	client.AssertDatabaseHas("todos", map[string]any{"title": "open"})
}

// create saves todo, embedding its title on PostgreSQL, as a request does.
func create(t *testing.T, client *laraveltest.Client, todo *models.Todo) {
	t.Helper()
	ctx := client.Context()
	if !tests.OnPostgres() {
		ctx = search.Muted(ctx) // SQLite can't store embeddings
	}
	if err := model.Create(ctx, todo); err != nil {
		t.Fatal(err)
	}
}

// path uses the created ID: PostgreSQL sequences don't restart between tests.
func path(todo *models.Todo) string {
	return fmt.Sprintf("/todos/%d", todo.ID)
}
