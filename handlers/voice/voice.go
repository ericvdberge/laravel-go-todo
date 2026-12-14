// Package voice carries out spoken commands from the todo page: the browser
// turns speech into text, and Post works out what to do with it. "Buy milk"
// adds a todo; "complete buy milk", "mark buy milk as done" or "I checked my
// email" complete the todo that means the same; "reopen …" and "delete …"
// do what they say.
package voice

import (
	"fmt"
	"log/slog"
	"strings"
	"unicode"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/search"
	"go.laravel.com/web"

	"app/models"
)

// minSimilarity is how close in meaning a todo must be to what was said
// before a command acts on it. It is higher than the search page's cutoff,
// because a command changes the todo rather than only listing it.
const minSimilarity = 0.55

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

	res, err := run(r, parse(form.Transcript))
	if err != nil {
		return web.Fail(err)
	}
	res.Transcript = form.Transcript

	inertia.Flash(r, "voice", res)

	return web.Back()
}

func run(r *web.Request, cmd command) (result, error) {
	res := result{Action: string(cmd.Action)}

	if cmd.Action == actionAdd {
		todo := models.Todo{Title: truncate(cmd.Subject, 255)}
		if err := model.Create(r, &todo); err != nil {
			return res, err
		}
		res.Title, res.OK, res.Message = todo.Title, true, fmt.Sprintf("Added “%s”", todo.Title)

		return res, nil
	}

	// Complete an open todo, reopen a completed one, delete any.
	var completed *bool
	switch cmd.Action {
	case actionComplete:
		completed = new(false)
	case actionReopen:
		completed = new(true)
	}

	todo, err := match(r, cmd.Subject, completed)
	if err != nil {
		return res, err
	}
	if todo == nil {
		kind := map[action]string{actionComplete: "open ", actionReopen: "completed "}[cmd.Action]
		res.Message = fmt.Sprintf("No %stodo matches “%s”", kind, cmd.Subject)

		return res, nil
	}

	res.Title, res.OK = todo.Title, true
	switch cmd.Action {
	case actionComplete:
		res.Message = fmt.Sprintf("Completed “%s”", todo.Title)
		err = model.Update(r, todo, db.Values{"completed": true})
	case actionReopen:
		res.Message = fmt.Sprintf("Reopened “%s”", todo.Title)
		err = model.Update(r, todo, db.Values{"completed": false})
	case actionDelete:
		res.Message = fmt.Sprintf("Deleted “%s”", todo.Title)
		err = model.Delete(r, todo)
	}

	return res, err
}

// match finds the todo that best means what was said, by its embedding.
// Without one (SQLite, or the embeddings service is down), it falls back to
// the todo that shares the most words with it.
func match(r *web.Request, subject string, completed *bool) (*models.Todo, error) {
	query := search.Query[models.Todo](subject).Semantic().MinSimilarity(minSimilarity).Limit(1)
	if completed != nil {
		query = query.WhereEq("completed", *completed)
	}

	found, err := query.Get(r)
	if err != nil {
		slog.WarnContext(r, "semantic match failed, matching voice command by words", "error", err)
	}
	if len(found) > 0 {
		return &found[0], nil
	}

	candidates := model.Query[models.Todo]().Scope(models.Ordered).Limit(500)
	if completed != nil {
		candidates = candidates.WhereEq("completed", *completed)
	}
	todos, err := candidates.Get(r)
	if err != nil {
		return nil, err
	}

	return bestByWords(subject, todos), nil
}

// stopWords carry no meaning of their own for matching.
var stopWords = map[string]bool{
	"the": true, "a": true, "an": true, "my": true, "to": true, "of": true, "for": true, "and": true,
	"i": true, "it": true, "on": true, "in": true, "at": true, "with": true,
	"de": true, "het": true, "een": true, "mijn": true, "van": true, "voor": true, "en": true,
}

// bestByWords returns the todo whose title shares the most words with
// subject, comparing stems ("checked" matches "check"), or nil when none
// shares at least half of its words.
func bestByWords(subject string, todos []models.Todo) *models.Todo {
	said := stems(subject)
	if len(said) == 0 {
		return nil
	}

	var best *models.Todo
	var bestScore float64
	for i := range todos {
		title := stems(todos[i].Title)
		if len(title) == 0 {
			continue
		}
		shared := 0
		for stem := range title {
			if said[stem] {
				shared++
			}
		}
		score := float64(shared) / float64(len(title))
		if shared > 0 && score >= 0.5 && score > bestScore {
			best, bestScore = &todos[i], score
		}
	}

	return best
}

func stems(text string) map[string]bool {
	set := map[string]bool{}
	for _, word := range strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '\''
	}) {
		if stopWords[word] {
			continue
		}
		if runes := []rune(word); len(runes) > 5 {
			word = string(runes[:5])
		}
		set[word] = true
	}

	return set
}

func truncate(s string, n int) string {
	if runes := []rune(s); len(runes) > n {
		return string(runes[:n])
	}

	return s
}
