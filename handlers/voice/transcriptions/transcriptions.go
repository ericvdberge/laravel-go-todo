// Package transcriptions turns a recorded voice command into text, for
// browsers whose own speech recognition is missing (Firefox) or can't reach
// its online service (Chromium, Brave, or Chrome behind a firewall).
package transcriptions

import (
	"log/slog"
	"net/http"
	"strings"

	"go.laravel.com/web"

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

	text, err := services.From(r).Speech.Transcribe(r, form.Audio.Attachment(), language(form.Language), form.Seconds)
	if err != nil {
		slog.WarnContext(r, "couldn't transcribe a voice command", "error", err)

		return web.JSON(transcription{Error: "Speech recognition is unavailable right now (is the speech service running?). Type your todo instead."}).
			WithStatus(http.StatusServiceUnavailable)
	}

	return web.JSON(transcription{Text: text})
}

// language turns a browser language such as "nl-NL" into Whisper's "nl".
func language(tag string) string {
	base, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(tag)), "-")
	if len(base) < 2 || len(base) > 3 || strings.Trim(base, "abcdefghijklmnopqrstuvwxyz") != "" {
		return ""
	}

	return base
}
