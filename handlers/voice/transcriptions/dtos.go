package transcriptions

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// transcriptionPostDto is a spoken command, recorded by the browser.
type transcriptionPostDto struct {
	// Audio is the recording: WebM from Chrome and Firefox, MP4 from Safari.
	Audio *web.Upload `json:"audio"`
	// Language is the browser's language, such as "nl-NL".
	Language string `json:"language"`
	// Seconds is how long the recording is.
	Seconds float64 `json:"seconds"`
}

func (f *transcriptionPostDto) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Audio, rule.Required, rule.Mimes("audio/*", "video/webm", "video/mp4"), rule.Max(5120)),
		rule.Field(&f.Language, rule.Max(35)),
		rule.Field(&f.Seconds, rule.Min(0), rule.Max(60)),
	)
}
