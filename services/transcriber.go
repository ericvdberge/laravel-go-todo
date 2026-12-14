package services

import (
	"context"
	"io"
	"strings"

	"github.com/openai/openai-go/v3"
)

// Transcriber turns speech into text through any OpenAI-compatible
// transcriptions API: the `transcription` container of docker-compose.yml
// (speaches, running NVIDIA Parakeet), or OpenAI itself.
type Transcriber struct {
	Client openai.Client
	Model  string
}

// Transcribe returns the text spoken in a WAV clip. The model detects the
// language: Parakeet knows 25 European languages, Dutch and English among them.
func (t *Transcriber) Transcribe(ctx context.Context, wav io.Reader) (string, error) {
	res, err := t.Client.Audio.Transcriptions.New(ctx, openai.AudioTranscriptionNewParams{
		File:           openai.File(wav, "dictation.wav", "audio/wav"),
		Model:          openai.AudioModel(t.Model),
		ResponseFormat: openai.AudioResponseFormatJSON,
	})
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(res.Text), nil
}
