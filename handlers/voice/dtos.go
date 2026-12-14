package voice

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

// voicePostDto is what the browser's speech recognition heard.
type voicePostDto struct {
	Transcript string `json:"transcript"`
}

func (f *voicePostDto) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Transcript, rule.Required, rule.Max(500)),
	)
}
