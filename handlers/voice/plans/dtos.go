package plans

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

// planPostDto is what the browser's speech recognition has heard so far.
type planPostDto struct {
	Transcript string `json:"transcript"`
}

func (f *planPostDto) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Transcript, rule.Required, rule.Max(500)),
	)
}
