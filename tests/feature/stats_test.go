package feature_test

import (
	"testing"

	"app/models"
	"app/tests"
)

func TestTheStatsPageCountsTodos(t *testing.T) {
	client := tests.New(t)
	create(t, client, &models.Todo{Title: "done", Completed: true})
	create(t, client, &models.Todo{Title: "open"})
	create(t, client, &models.Todo{Title: "also open"})

	client.Get("/stats").
		AssertOK().
		AssertInertia("Stats/Index").
		AssertProp("total", 3).
		AssertProp("completed", 1).
		AssertProp("remaining", 2)
}
