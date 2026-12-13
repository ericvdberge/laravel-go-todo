// Package transcriptions turns a dictated clip into text for a new todo, with
// the speech-to-text model of the `transcription` container.
package transcriptions

import (
	"errors"
	"net"
	"net/http"

	"github.com/openai/openai-go/v3"
	"go.laravel.com/web"

	"app/services"
)

type transcription struct {
	Text string `json:"text"`
}

// Post answers with the clip's text as JSON. The page puts it in the new
// todo's field, so it can be corrected before it's added.
func Post(r *web.Request) *web.Response {
	form, err := r.Validate[transcriptionPostDto]()
	if err != nil {
		return web.Fail(err)
	}

	audio, err := form.Audio.Open()
	if err != nil {
		return web.Fail(err)
	}
	defer audio.Close()

	language := form.Language
	if language == "auto" {
		language = "" // the model detects it
	}

	text, err := services.From(r).Transcriber.Transcribe(r, audio, language)
	if unavailable(err) {
		return web.Abortf(http.StatusServiceUnavailable, "Transcription isn't available yet. Try again in a minute.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(transcription{Text: text})
}

// unavailable reports whether the transcription service is down, or up but
// without its model yet: on a first start, speaches is still downloading it
// and answers 404 for a model it doesn't have.
func unavailable(err error) bool {
	var apiErr *openai.Error
	if errors.As(err, &apiErr) {
		return apiErr.StatusCode == http.StatusNotFound || apiErr.StatusCode == http.StatusServiceUnavailable
	}

	var netErr net.Error // no answer at all: down, or not started yet

	return errors.As(err, &netErr)
}
