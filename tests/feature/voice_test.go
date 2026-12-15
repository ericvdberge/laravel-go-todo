package feature_test

import (
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/models"
	"app/services"
	"app/tests"
)

// say sends a spoken command, answered by assistant.
func say(client *laraveltest.Client, assistant *tests.FakeAssistant, transcript string) *webtest.Response {
	services.From(client.Context()).Assistant = assistant

	return client.From("/").Post("/voice", url.Values{"transcript": {transcript}}).AssertRedirect("/")
}

func TestTheAssistantIsShownTheTodosTheToolsAndWhatWasSaid(t *testing.T) {
	client := tests.New(t)
	todo := &models.Todo{Title: "Check my email"}
	create(t, client, todo)
	assistant := tests.Calls("complete_todo", map[string]any{"id": todo.ID})

	say(client, assistant, "I checked my email")

	if !strings.Contains(assistant.Input, fmt.Sprintf("%d: Check my email [open]", todo.ID)) || !strings.HasSuffix(assistant.Input, `The user said: "I checked my email"`) {
		t.Errorf("the assistant was asked:\n%s", assistant.Input)
	}
	if want := []string{"add_todo", "complete_todo", "reopen_todo", "delete_todo"}; !slices.Equal(assistant.Tools, want) {
		t.Errorf("the assistant got the tools %v, want %v", assistant.Tools, want)
	}
}

func TestAddTodoAddsIt(t *testing.T) {
	client := tests.New(t)

	say(client, tests.Calls("add_todo", map[string]any{"title": "Call mom"}), "remind me to call mom").
		AssertFlash("voice.message", "Added “Call mom”")
	client.AssertDatabaseHas("todos", map[string]any{"title": "Call mom", "completed": false})
}

func TestAddTodoLeavesOutTheStateTheModelCopied(t *testing.T) {
	client := tests.New(t)

	say(client, tests.Calls("add_todo", map[string]any{"title": "Brood kopen [open]"}), "herinner me eraan om brood te kopen").
		AssertFlash("voice.message", "Added “Brood kopen”")
}

func TestAddTodoDoesNotAddAnOpenTodoAgain(t *testing.T) {
	client := tests.New(t)
	create(t, client, &models.Todo{Title: "Pay the electricity bill"})

	say(client, tests.Calls("add_todo", map[string]any{"title": "pay the electricity bill"}), "I pay the electricity bill").
		AssertFlash("voice.ok", false).
		AssertFlash("voice.message", "“Pay the electricity bill” is already on your list")
	client.AssertDatabaseCount("todos", 1)
}

func TestAddTodoAddsADoneTodoAgain(t *testing.T) {
	client := tests.New(t)
	create(t, client, &models.Todo{Title: "Pay the electricity bill", Completed: true}) // a bill comes back every month

	say(client, tests.Calls("add_todo", map[string]any{"title": "Pay the electricity bill"}), "remind me to pay the electricity bill").
		AssertFlash("voice.message", "Added “Pay the electricity bill”")
	client.AssertDatabaseCount("todos", 2)
}

func TestCompleteTodoCompletesTheChosenTodo(t *testing.T) {
	client := tests.New(t)
	email := &models.Todo{Title: "Check my email"}
	create(t, client, email)
	create(t, client, &models.Todo{Title: "Buy milk"})

	say(client, tests.Calls("complete_todo", map[string]any{"id": email.ID}), "I checked my email").
		AssertFlash("voice.message", "Completed “Check my email”")
	client.AssertDatabaseHas("todos", map[string]any{"title": "Check my email", "completed": true})
	client.AssertDatabaseHas("todos", map[string]any{"title": "Buy milk", "completed": false})

	say(client, tests.Calls("complete_todo", map[string]any{"id": email.ID}), "I checked my email").
		AssertFlash("voice.ok", false).
		AssertFlash("voice.message", "“Check my email” is already done")
}

func TestReopenTodoAndDeleteTodo(t *testing.T) {
	client := tests.New(t)
	milk := &models.Todo{Title: "Buy milk", Completed: true}
	create(t, client, milk)

	say(client, tests.Calls("reopen_todo", map[string]any{"id": milk.ID}), "I didn't buy milk after all").
		AssertFlash("voice.message", "Reopened “Buy milk”")
	client.AssertDatabaseHas("todos", map[string]any{"title": "Buy milk", "completed": false})

	say(client, tests.Calls("reopen_todo", map[string]any{"id": milk.ID}), "reopen buy milk").
		AssertFlash("voice.message", "“Buy milk” isn't done")

	say(client, tests.Calls("delete_todo", map[string]any{"id": milk.ID}), "forget the milk").
		AssertFlash("voice.message", "Deleted “Buy milk”")
	client.AssertDatabaseCount("todos", 0)
}

func TestATodoThatDoesNotExistChangesNothing(t *testing.T) {
	client := tests.New(t)
	create(t, client, &models.Todo{Title: "Buy milk"})

	say(client, tests.Calls("delete_todo", map[string]any{"id": 9999}), "delete walk the dog").
		AssertFlash("voice.ok", false)
	client.AssertDatabaseCount("todos", 1)
}

func TestAnUnavailableAssistantChangesNothing(t *testing.T) {
	client := tests.New(t)

	say(client, &tests.FakeAssistant{Err: errors.New("connection refused")}, "buy milk").
		AssertFlash("voice.ok", false)
	client.AssertDatabaseCount("todos", 0)
}

func TestAnUnknownToolChangesNothing(t *testing.T) {
	client := tests.New(t)

	say(client, tests.Calls("order_pizza", map[string]any{"title": "pepperoni"}), "order a pizza").
		AssertFlash("voice.ok", false)
	client.AssertDatabaseCount("todos", 0)
}

func TestAVoiceCommandNeedsATranscript(t *testing.T) {
	client := tests.New(t)

	client.From("/").Post("/voice", url.Values{"transcript": {""}}).AssertInvalid("transcript")
}

func TestACommandPlannedWhileTalkingIsCarriedOutWithoutAskingAgain(t *testing.T) {
	client := tests.New(t)
	assistant := tests.Calls("add_todo", map[string]any{"title": "Call mom"})
	services.From(client.Context()).Assistant = assistant

	client.Post("/voice/plans", url.Values{"transcript": {"remind me to call mom"}}).AssertNoContent()
	client.AssertDatabaseCount("todos", 0) // planning changes nothing

	// The final words differ only in case and punctuation.
	say(client, assistant, "Remind me to call mom.").AssertFlash("voice.message", "Added “Call mom”")
	if n := assistant.Asked.Load(); n != 1 {
		t.Errorf("the assistant was asked %d times, want once", n)
	}

	// Saying it again asks again: a plan is used once.
	say(client, assistant, "Remind me to call mom.")
	if n := assistant.Asked.Load(); n != 2 {
		t.Errorf("the assistant was asked %d times, want twice", n)
	}
}

func TestAPlanForOtherWordsIsNotUsed(t *testing.T) {
	client := tests.New(t)
	assistant := tests.Calls("add_todo", map[string]any{"title": "Call mom"})
	services.From(client.Context()).Assistant = assistant

	client.Post("/voice/plans", url.Values{"transcript": {"remind me to"}}).AssertNoContent()
	say(client, assistant, "remind me to call mom")

	if n := assistant.Asked.Load(); n != 2 {
		t.Errorf("the assistant was asked %d times, want twice", n)
	}
}

func TestAPlanNeedsATranscript(t *testing.T) {
	client := tests.New(t)

	client.Post("/voice/plans", url.Values{"transcript": {""}}).AssertInvalid("transcript")
}
