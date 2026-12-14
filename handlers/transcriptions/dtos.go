package transcriptions

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// transcriptionPostDto is a dictated clip: 16 kHz mono WAV, recorded and
// converted by the page.
type transcriptionPostDto struct {
	Audio *web.Upload `json:"audio"`
}

func (f *transcriptionPostDto) Rules() validation.Rules {
	return validation.For(f,
		// 10 MB is about five minutes of 16 kHz mono WAV.
		rule.Field(&f.Audio, rule.Required, rule.Mimes("wav"), rule.Max(10240)),
	)
}
