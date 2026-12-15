// Package voice carries out spoken commands from the todo page. The browser
// turns speech into text. The todos closest in meaning to it are looked up
// through their embeddings, and a small language model, shown those todos,
// calls the tool that does what was meant: add a todo, or complete, reopen
// or delete one of them.
package voice

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"unicode"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/search"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

const (
	// instructions tell the model its job. It decides what a sentence means.
	// They and the tools stay the same between commands, so the model
	// server can reuse their processing; what changes goes in the message.
	instructions = `You manage the user's todo list by calling tools. They talk to you, and speech recognition may mishear a word.
Always answer with exactly one tool call, never with text: pick the tool that does what they mean.`

	// message shows the model the todos the command may be about, one per
	// line as "id: title [open|done]", then the command. Few words keep the
	// model fast; saying what the todos are for keeps it from mixing their
	// words into a new todo's title.
	message = "Existing todos (id: title [state]), for complete_todo, reopen_todo and delete_todo:\n%s\n\nThe user said: %q"

	// relevant is how many of the todos closest in meaning to what was said
	// the model is shown. Without embeddings, it is shown the `recent`
	// latest todos instead.
	relevant = 5
	recent   = 30
	// minSimilarity leaves out todos unrelated to what was said. It is low:
	// the model, not the cutoff, decides which todo is meant.
	minSimilarity = 0.3
)

// result is flashed to the page as "voice", for the banner under the form.
type result struct {
	Transcript string `json:"transcript"`
	Action     string `json:"action"`
	Title      string `json:"title"`
	Message    string `json:"message"`
	OK         bool   `json:"ok"`
}

func Post(r *web.Request) *web.Response {
	form, err := r.Validate[voicePostDto]()
	if err != nil {
		return web.Fail(err)
	}

	res, err := run(r, form.Transcript)
	if err != nil {
		return web.Fail(err)
	}
	res.Transcript = form.Transcript

	inertia.Flash(r, "voice", res)

	return web.Back()
}

// Plan asks the model which tool the transcript calls for, without running
// it. The answer is kept for a little while, so planning what the user said
// while they were still talking saves Post from asking again: Post, and a
// Plan for the same words, share the answer, or wait for the one under way.
func Plan(ctx context.Context, transcript string) (services.ToolCall, error) {
	return services.From(ctx).Plans.Do(ctx, planKey(transcript), func(ctx context.Context) (services.ToolCall, error) {
		todos, err := candidates(ctx, transcript)
		if err != nil {
			return services.ToolCall{}, err
		}

		return services.From(ctx).Assistant.CallTool(ctx, instructions, prompt(todos, transcript), specs())
	})
}

// planKey is what was said, ignoring case, punctuation and spacing, which
// speech recognition may change once it settles on the final words.
func planKey(transcript string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(transcript), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}), " ")
}

// run asks the model which tool the transcript calls for, and runs it. The
// plan is used once: saying it again asks the model again, about the todos
// as they are then.
func run(r *web.Request, transcript string) (result, error) {
	call, err := Plan(r, transcript)
	services.From(r).Plans.Forget(planKey(transcript))
	if err != nil {
		slog.WarnContext(r, "the assistant couldn't interpret a voice command", "error", err)

		return result{Message: "The assistant is unavailable right now (is the assistant service running?). Type your todo instead."}, nil
	}

	for _, t := range tools {
		if t.spec.Name != call.Name {
			continue
		}
		var args arguments
		if err := json.Unmarshal(call.Arguments, &args); err != nil {
			return result{Message: fmt.Sprintf("The assistant called %s with arguments it can't use: %s", call.Name, call.Arguments)}, nil
		}
		args.said = transcript

		return t.run(r, args)
	}

	return result{Message: fmt.Sprintf("The assistant called %s, which isn't one of its tools.", call.Name)}, nil
}

// Warm has the assistant read its instructions and tools once, throwing the
// answer away, so the model server has them processed before the first real
// command (it reuses that work for every command after).
func Warm(ctx context.Context) error {
	_, err := services.From(ctx).Assistant.CallTool(ctx, instructions, prompt(nil, "hello"), specs())

	return err
}

func prompt(todos []models.Todo, transcript string) string {
	lines := make([]string, len(todos))
	for i, todo := range todos {
		state := "open"
		if todo.Completed {
			state = "done"
		}
		lines[i] = fmt.Sprintf("%d: %s [%s]", todo.ID, todo.Title, state)
	}
	if len(lines) == 0 {
		lines = []string{"(none)"}
	}

	return fmt.Sprintf(message, strings.Join(lines, "\n"), transcript)
}

func specs() []services.Tool {
	specs := make([]services.Tool, len(tools))
	for i, t := range tools {
		specs[i] = t.spec
	}

	return specs
}

// candidates are the todos closest in meaning to what was said. Without
// embeddings (SQLite, or the embeddings service is down), they are the most
// recent todos, open ones first.
func candidates(ctx context.Context, transcript string) ([]models.Todo, error) {
	todos, err := search.Query[models.Todo](transcript).Semantic().MinSimilarity(minSimilarity).Limit(relevant).Get(ctx)
	if err == nil {
		return todos, nil
	}
	slog.WarnContext(ctx, "semantic search failed, showing the assistant the latest todos", "error", err)

	return model.Query[models.Todo]().Scope(models.Ordered).Limit(recent).Get(ctx)
}
