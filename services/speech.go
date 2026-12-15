package services

import (
	"context"
	"math"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"go.laravel.com/httpclient"
)

// Speech turns recorded speech into text with a Whisper model: the `speech`
// container of docker-compose.yml (whisper.cpp's server). The todo pages use it
// when the browser's own speech recognition isn't there or doesn't work.
type Speech struct {
	// Client is set up with the server's base URL, e.g. http://speech/v1.
	Client *httpclient.Client
}

// Transcribe returns what was said in audio, a recording of the given length
// in a language such as "en" or "nl" ("" lets the model guess it, which is
// slower and goes wrong more often on a few words).
func (s *Speech) Transcribe(ctx context.Context, audio httpclient.Attachment, language string, seconds float64) (string, error) {
	form := url.Values{"response_format": {"json"}, "temperature": {"0"}}
	if language != "" {
		form.Set("language", language)
	}
	if seconds > 0 {
		form.Set("audio_ctx", strconv.Itoa(AudioContext(seconds)))
	}

	res, err := s.Client.Form(form).Attach("file", audio).PostJSON[struct {
		Text string `json:"text"`
	}](ctx, "/audio/transcriptions")
	if err != nil {
		return "", err
	}

	return clean(res.Text), nil
}

// AudioContext is how much of Whisper's 30-second window (1500 positions, 50
// a second) to use for a recording of this length. Whisper always reads the
// whole window, so a 2-second command would take as long as 30 seconds of
// speech; reading only what was recorded, with a little room, makes it about
// three times as fast. Too little room and the model starts to mishear.
func AudioContext(seconds float64) int {
	return min(int(math.Ceil(seconds*50))+64, 1500)
}

// nonSpeech is how Whisper marks what isn't speech: [BLANK_AUDIO], (music)...
var nonSpeech = regexp.MustCompile(`\[[^\]]*\]|\([^)]*\)|\*[^*]*\*`)

func clean(text string) string {
	return strings.Join(strings.Fields(nonSpeech.ReplaceAllString(text, " ")), " ")
}
