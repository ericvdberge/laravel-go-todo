// Package plans lets the todo page start on a voice command while the user is
// still talking: Post asks the model what the words so far call for, and
// keeps its answer, which voice.Post then uses if the user said no more.
package plans

import (
	"context"
	"errors"
	"log/slog"

	"go.laravel.com/web"

	"app/handlers/voice"
)

func Post(r *web.Request) *web.Response {
	form, err := r.Validate[planPostDto]()
	if err != nil {
		return web.Fail(err)
	}

	// A plan is only a head start: when it fails, voice.Post asks again.
	if _, err := voice.Plan(r, form.Transcript); err != nil && !errors.Is(err, context.Canceled) {
		slog.WarnContext(r, "couldn't plan a voice command ahead", "error", err)
	}

	return web.NoContent()
}
