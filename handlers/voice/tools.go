package voice

import (
	"context"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"unicode"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/search"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

// arguments are what the model fills in: a new todo's title, or the id of
// one of the todos it was shown.
type arguments struct {
	Title string `json:"title"`
	ID    int64  `json:"id"`

	// said is what the user said, which the todo must be about.
	said string
}

// tool is a tool the model may call, and what calling it does.
type tool struct {
	spec services.Tool
	run  func(r *web.Request, args arguments) (result, error)
}

var tools = []tool{
	{
		spec: services.Tool{
			Name:        "add_todo",
			Description: "Add a new todo: something the user wants or needs to do.",
			// Asking the model to fix misheard words here made it drop the verb
			// ("Remind me to buy milk" became "Milk"): 11 of 18 test commands
			// came out right, against 17 with this, which turns "By milk" into
			// "Buy milk" all the same.
			Parameters: parameter("title", "string", "The new todo: what the user said, rephrased as a short todo list item starting with a capital letter."),
		},
		run: add,
	},
	{
		spec: services.Tool{
			Name:        "complete_todo",
			Description: "Mark an open todo as done: the user says they did it, or asks to complete or check it off.",
			Parameters:  parameter("id", "integer", "The todo's id."),
		},
		run: change("complete", "Completed", func(todo *models.Todo) (string, db.Values) {
			if todo.Completed {
				return "is already done", nil
			}

			return "", db.Values{"completed": true}
		}),
	},
	{
		spec: services.Tool{
			Name:        "reopen_todo",
			Description: "Mark a done todo as open again: the user says they didn't do it after all, or asks to reopen it.",
			Parameters:  parameter("id", "integer", "The todo's id."),
		},
		run: change("reopen", "Reopened", func(todo *models.Todo) (string, db.Values) {
			if !todo.Completed {
				return "isn't done", nil
			}

			return "", db.Values{"completed": false}
		}),
	},
	{
		spec: services.Tool{
			Name:        "delete_todo",
			Description: "Remove a todo from the list: the user no longer wants or needs to do it, or asks to delete it.",
			Parameters:  parameter("id", "integer", "The todo's id."),
		},
		run: change("delete", "Deleted", func(*models.Todo) (string, db.Values) { return "", nil }),
	},
}

// parameter is a JSON Schema object with one required property.
func parameter(name, typ, description string) map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			name: map[string]any{"type": typ, "description": description},
		},
		"required": []string{name},
	}
}

func add(r *web.Request, args arguments) (result, error) {
	title := cleanTitle(args.Title)
	if title == "" {
		return result{Action: "add", Message: "The assistant didn't say what to add."}, nil
	}
	if runes := []rune(title); len(runes) > 255 {
		title = string(runes[:255])
	}

	// "I paid the bill", misheard as "I pay the bill", would add the bill
	// again: an open todo with the same title is reported instead.
	same, err := model.Query[models.Todo]().WhereEq("completed", false).WhereLike("title", title, false).Pluck[string](r, "title")
	if err != nil {
		return result{}, err
	}
	for _, t := range same {
		if strings.EqualFold(t, title) { // like also matches what % and _ in the title stand for
			return result{Action: "add", Title: t, Message: fmt.Sprintf("“%s” is already on your list", t)}, nil
		}
	}

	todo := models.Todo{Title: title}
	if err := model.Create(r, &todo); err != nil {
		return result{}, err
	}

	return result{Action: "add", Title: todo.Title, OK: true, Message: fmt.Sprintf("Added “%s”", todo.Title)}, nil
}

// change runs a tool on the todo with the id the model chose. decide says
// why the todo can't be changed, or which values to update it with (none:
// delete it).
func change(action, verb string, decide func(*models.Todo) (string, db.Values)) func(*web.Request, arguments) (result, error) {
	return func(r *web.Request, args arguments) (result, error) {
		res := result{Action: action}

		todo, err := model.Find[models.Todo](r, args.ID)
		if db.IsNotFound(err) {
			res.Message = fmt.Sprintf("The assistant chose todo %d, which doesn't exist.", args.ID)

			return res, nil
		}
		if err != nil {
			return res, err
		}
		if !about(r, &todo, args.said, action != "delete") {
			res.Message = fmt.Sprintf("Nothing changed: no todo seems to match what you said (the assistant picked “%s”).", todo.Title)

			return res, nil
		}
		res.Title = todo.Title

		reason, values := decide(&todo)
		switch {
		case reason != "":
			res.Message = fmt.Sprintf("“%s” %s", todo.Title, reason)

			return res, nil
		case values == nil:
			err = model.Delete(r, &todo)
		default:
			err = model.Update(r, &todo, values)
		}
		if err != nil {
			return res, err
		}

		res.OK, res.Message = true, fmt.Sprintf("%s “%s”", verb, todo.Title)

		return res, nil
	}
}

// sameTodo is the least similarity in meaning between what was said and the
// todo the model chose to change. The small model picks one of the todos it
// is shown even when the todo meant isn't on the list ("forget about the
// karate lessons" deleted "Renew the gym membership"): on 30 test commands,
// the todos meant were at least 0.41 alike, those picked wrongly 0.30–0.35.
const sameTodo = 0.4

// about reports whether todo is what was said about: close in meaning, or,
// if a shared word will do, sharing a word with it ("Ik heb de huur
// overgemaakt" is only 0.30 alike to "Huur overmaken", as Dutch verbs change
// their shape). A deletion can't be undone, so it needs the meaning: a word
// alone let "Demind the call plan", misheard, delete "Call grandma". Without
// embeddings (SQLite, or the embeddings service is down), it trusts the model.
func about(ctx context.Context, todo *models.Todo, said string, word bool) bool {
	if said == "" || word && sharesWord(todo.Title, said) {
		return true
	}

	ids, err := search.Query[models.Todo](said).Semantic().MinSimilarity(sameTodo).WhereEq("id", todo.ID).Keys(ctx)
	if err != nil {
		slog.WarnContext(ctx, "couldn't check that the todo is what was said about", "error", err)

		return true
	}

	return len(ids) > 0
}

// sharesWord reports whether a and b have a word of 4 or more letters in
// common, ignoring case.
func sharesWord(a, b string) bool {
	split := func(s string) []string {
		return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	}
	words := map[string]bool{}
	for _, w := range split(a) {
		if len([]rune(w)) >= 4 {
			words[w] = true
		}
	}
	for _, w := range split(b) {
		if words[w] {
			return true
		}
	}

	return false
}

// state is how the model is shown whether a todo is done, which it sometimes
// copies into a new todo's title ("Brood kopen [open]").
var state = regexp.MustCompile(`\s*\[(open|done)\]\s*$`)

// cleanTitle is the title the model wrote, without what it copied from the list.
func cleanTitle(title string) string {
	return strings.TrimSpace(state.ReplaceAllString(strings.TrimSpace(title), ""))
}
