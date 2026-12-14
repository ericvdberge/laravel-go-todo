package feature_test

import (
	"net/url"
	"testing"

	"app/models"
	"app/tests"
)

func TestSayingATodoAddsIt(t *testing.T) {
	client := tests.New(t)

	client.From("/").Post("/voice", url.Values{"transcript": {"remind me to call mom"}}).
		AssertRedirect("/").
		AssertFlash("voice.message", "Added “Call mom”")
	client.AssertDatabaseHas("todos", map[string]any{"title": "Call mom", "completed": false})
}

func TestSayingItsDoneCompletesTheMatchingTodo(t *testing.T) {
	client := tests.New(t)
	create(t, client, &models.Todo{Title: "Check my email"})
	create(t, client, &models.Todo{Title: "Buy milk"})

	client.From("/").Post("/voice", url.Values{"transcript": {"I checked my email"}}).
		AssertRedirect("/").
		AssertFlash("voice.message", "Completed “Check my email”")
	client.AssertDatabaseHas("todos", map[string]any{"title": "Check my email", "completed": true})
	client.AssertDatabaseHas("todos", map[string]any{"title": "Buy milk", "completed": false})
}

func TestVoiceCommandsReopenAndDelete(t *testing.T) {
	client := tests.New(t)
	create(t, client, &models.Todo{Title: "Buy milk", Completed: true})

	client.From("/").Post("/voice", url.Values{"transcript": {"mark buy milk as not done"}}).AssertRedirect("/")
	client.AssertDatabaseHas("todos", map[string]any{"title": "Buy milk", "completed": false})

	client.From("/").Post("/voice", url.Values{"transcript": {"delete buy milk"}}).AssertRedirect("/")
	client.AssertDatabaseCount("todos", 0)
}

func TestAVoiceCommandThatMatchesNothingChangesNothing(t *testing.T) {
	client := tests.New(t)
	create(t, client, &models.Todo{Title: "Buy milk"})

	client.From("/").Post("/voice", url.Values{"transcript": {"complete walk the dog"}}).
		AssertRedirect("/").
		AssertFlash("voice.ok", false)
	client.AssertDatabaseHas("todos", map[string]any{"title": "Buy milk", "completed": false})
}

func TestAVoiceCommandNeedsATranscript(t *testing.T) {
	client := tests.New(t)

	client.From("/").Post("/voice", url.Values{"transcript": {""}}).AssertInvalid("transcript")
}
