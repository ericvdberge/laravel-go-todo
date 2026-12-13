package transcriptions

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// languages are the languages the page lets you dictate in: "auto" lets
// Whisper detect it, which is less reliable for a clip of a few words.
var languages = []string{"auto", "nl", "en"}

// transcriptionPostDto is a dictated clip: 16 kHz mono WAV, recorded and
// encoded by the page, so the whisper.cpp server needs no ffmpeg.
type transcriptionPostDto struct {
	Audio    *web.Upload `json:"audio"`
	Language string      `json:"language"`
}

func (f *transcriptionPostDto) Rules() validation.Rules {
	return validation.For(f,
		// 10 MB is about five minutes of 16 kHz mono WAV.
		rule.Field(&f.Audio, rule.Required, rule.Mimes("wav"), rule.Max(10240)),
		rule.Field(&f.Language, rule.Required, rule.In(languages...)),
	)
}
