package services

import (
	"context"
	"io"
	"strings"

	"github.com/openai/openai-go/v3"
)

// Transcriber turns speech into text through any OpenAI-compatible
// transcriptions API: the `transcription` container of docker-compose.yml
// (speaches, which runs Whisper with faster-whisper), or OpenAI itself.
type Transcriber struct {
	Client openai.Client
	Model  string
}

// Transcribe returns the text spoken in a WAV clip. The language is an
// ISO-639-1 code such as "nl"; an empty one lets the model detect it.
func (t *Transcriber) Transcribe(ctx context.Context, wav io.Reader, language string) (string, error) {
	params := openai.AudioTranscriptionNewParams{
		File:           openai.File(wav, "dictation.wav", "audio/wav"),
		Model:          openai.AudioModel(t.Model),
		ResponseFormat: openai.AudioResponseFormatJSON,
		Temperature:    openai.Float(0),
	}
	if language != "" {
		params.Language = openai.String(language)
	}

	res, err := t.Client.Audio.Transcriptions.New(ctx, params)
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(res.Text), nil
}

// Install asks speaches to download the model from Hugging Face, which it
// only does when asked (POST /v1/models/{id}). It answers once the model is
// on disk, at once when it already is. OpenAI has no such endpoint.
func (t *Transcriber) Install(ctx context.Context) error {
	return t.Client.Post(ctx, "models/"+t.Model, nil, nil)
}
