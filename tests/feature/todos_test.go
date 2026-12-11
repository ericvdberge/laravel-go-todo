package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestTheTodoPageRenders(t *testing.T) {
	client := tests.New(t)
	create(t, client, &models.Todo{Title: "Try Laravel Go"})

	client.Get("/").AssertOK().AssertInertia("Todos/Index")
}

func TestATodoCanBeCreatedFromTheWebForm(t *testing.T) {
	client := tests.New(t)

	client.From("/").Post("/todos", url.Values{"title": {"Buy milk"}}).AssertRedirect("/")
	client.AssertDatabaseHas("todos", map[string]any{"title": "Buy milk", "completed": false})
}

func TestATodoNeedsATitle(t *testing.T) {
	client := tests.New(t)

	client.From("/").Post("/todos", url.Values{"title": {""}}).AssertInvalid("title")
	client.AssertDatabaseCount("todos", 0)
}

func TestTheAPICanCreateToggleAndDeleteATodo(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/todos", map[string]any{"title": "Write tests"}).
		AssertCreated().
		AssertJSONPath("title", "Write tests").
		AssertJSONPath("completed", false)

	client.PatchJSON("/api/todos/1", map[string]any{"completed": true}).
		AssertOK().
		AssertJSONPath("completed", true).
		AssertJSONPath("title", "Write tests")

	client.GetJSON("/api/todos").AssertOK().AssertJSONPath("0.title", "Write tests")

	client.DeleteJSON("/api/todos/1").AssertNoContent()
	client.AssertDatabaseCount("todos", 0)
	client.GetJSON("/api/todos/1").AssertNotFound()
}

func TestCompletedTodosCanBeCleared(t *testing.T) {
	client := tests.New(t)
	create(t, client, &models.Todo{Title: "done", Completed: true})
	create(t, client, &models.Todo{Title: "open"})

	client.From("/").Delete("/todos").AssertRedirect("/")
	client.AssertDatabaseCount("todos", 1)
	client.AssertDatabaseHas("todos", map[string]any{"title": "open"})
}

func create(t *testing.T, client *laraveltest.Client, todo *models.Todo) {
	t.Helper()
	if err := model.Create(client.Context(), todo); err != nil {
		t.Fatal(err)
	}
}
