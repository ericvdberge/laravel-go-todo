// Package transcriptions turns a recorded voice command into text, for
// browsers whose own speech recognition is missing (Firefox) or can't reach
// its online service (Chromium, Brave, or Chrome behind a firewall).
package transcriptions

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type transcription struct {
	Text  string `json:"text"`
	Error string `json:"error,omitempty"`
}

func Post(r *web.Request) *web.Response {
	form, err := r.Validate[transcriptionPostDto]()
	if err != nil {
		return web.Fail(err)
	}

	todos, err := context(r)
	if err != nil {
		return web.Fail(err)
	}

	text, err := services.From(r).Speech.Transcribe(r, form.Audio.Attachment(), language(form.Language), form.Seconds, todos)
	if errors.Is(err, services.ErrUnclear) {
		return web.JSON(transcription{
			Text:  text,
			Error: fmt.Sprintf("Couldn't hear that clearly, it sounded like “%s”. Is there a lot of noise or talking? Try again closer to the microphone.", text),
		}).WithStatus(http.StatusUnprocessableEntity)
	}
	if err != nil {
		slog.WarnContext(r, "couldn't transcribe a voice command", "error", err)

		return web.JSON(transcription{Error: "Speech recognition is unavailable right now (is the speech service running?). Type your todo instead."}).
			WithStatus(http.StatusServiceUnavailable)
	}

	return web.JSON(transcription{Text: text})
}

// contextTodos is how many todos Whisper reads before the recording.
// Twenty transcribed short commands better than ten, and cost ~0.5 s.
const contextTodos = 20

// context is the latest open todos, as sentences: the words someone is
// likely to say, which help Whisper hear "buy milk" rather than "bye milk".
func context(r *web.Request) (string, error) {
	titles, err := model.Query[models.Todo]().WhereEq("completed", false).Latest("id").Limit(contextTodos).Pluck[string](r, "title")
	if err != nil {
		return "", err
	}

	var text strings.Builder
	for _, title := range titles {
		text.WriteString(strings.TrimRight(strings.TrimSpace(title), ".!?"))
		text.WriteString(". ")
	}

	return strings.TrimSpace(text.String()), nil
}

// language turns a browser language such as "nl-NL" into Whisper's "nl".
func language(tag string) string {
	base, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(tag)), "-")
	if len(base) < 2 || len(base) > 3 || strings.Trim(base, "abcdefghijklmnopqrstuvwxyz") != "" {
		return ""
	}

	return base
}
