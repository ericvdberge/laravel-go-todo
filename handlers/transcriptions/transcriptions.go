// Package transcriptions turns a dictated clip into text for a new todo, with
// the whisper.cpp server of the `transcription` container.
package transcriptions

import (
	"errors"
	"net/http"
	"net/url"
	"strings"

	"go.laravel.com/httpclient"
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

	res, err := services.From(r).Transcription.
		Attach("file", form.Audio.Attachment()).
		Form(url.Values{
			"language":        {form.Language},
			"response_format": {"json"},
			"temperature":     {"0"},
		}).
		Post(r, "/inference")

	// Down, or still downloading or loading its model (503 from /inference).
	var failed *httpclient.ConnectionError
	var status *httpclient.StatusError
	if errors.As(err, &failed) || (errors.As(err, &status) && status.Response.Status == http.StatusServiceUnavailable) {
		return web.Abortf(http.StatusServiceUnavailable, "Transcription isn't available yet. Try again in a minute.")
	}
	if err != nil {
		return web.Fail(err)
	}

	result, err := res.JSON[transcription]()
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(transcription{Text: strings.TrimSpace(result.Text)})
}
