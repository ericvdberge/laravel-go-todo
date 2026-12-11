package feature_test

import (
	"testing"

	"app/tests"
)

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

func TestTheAPIRejectsATodoWithoutATitle(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/todos", map[string]any{"title": ""}).AssertUnprocessable().AssertInvalid("title")
	client.AssertDatabaseCount("todos", 0)
}
