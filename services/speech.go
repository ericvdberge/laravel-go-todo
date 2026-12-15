package services

import (
	"context"
	"errors"
	"math"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"go.laravel.com/httpclient"
)

// Speech turns recorded speech into text with a Whisper model: the `speech`
// container of docker-compose.yml (whisper.cpp's server). The todo pages use it
// when the browser's own speech recognition isn't there or doesn't work.
type Speech struct {
	// Client is set up with the server's base URL, e.g. http://speech/v1.
	Client *httpclient.Client
}

// ErrUnclear is returned, with the text, when Whisper wasn't sure of what it
// heard: mostly when background noise or other voices drowned out the speaker.
var ErrUnclear = errors.New("speech: unclear recording")

// Whisper's text is a guess when a part of it has an average log-probability
// per token below unclear, or a word a probability below unclearWord. On 170
// test commands (noisy rooms; voices far away, mumbled, quiet or over a
// phone), that caught 35 of the 72 heard wrong, and 2 of the 85 heard right.
// The rest of the wrong ones Whisper was sure of.
const (
	unclear     = -0.4
	unclearWord = 0.15
)

// Transcribe returns what was said in audio, a recording of the given length
// in a language such as "en" or "nl" ("" lets the model guess it, which is
// slower and goes wrong more often on a few words). context is text the
// speaker might say words from, such as their todos: Whisper reads it as what
// came before, which helps it pick between words that sound alike ("buy
// milk", not "bye milk") in a command too short to tell them apart.
//
// When Whisper wasn't sure of a part of it, it returns the text with ErrUnclear.
func (s *Speech) Transcribe(ctx context.Context, audio httpclient.Attachment, language string, seconds float64, context string) (string, error) {
	form := url.Values{"response_format": {"verbose_json"}, "temperature": {"0"}}
	if language != "" {
		form.Set("language", language)
	}
	if context != "" {
		form.Set("prompt", context)
	}
	if seconds > 0 {
		form.Set("audio_ctx", strconv.Itoa(AudioContext(seconds)))
	}

	res, err := s.Client.Form(form).Attach("file", audio).PostJSON[struct {
		Text     string `json:"text"`
		Segments []struct {
			AvgLogprob float64 `json:"avg_logprob"`
			Words      []struct {
				Word        string  `json:"word"`
				Probability float64 `json:"probability"`
			} `json:"words"`
		} `json:"segments"`
	}](ctx, "/audio/transcriptions")
	if err != nil {
		return "", err
	}

	text := clean(res.Text)
	if text == "" {
		return text, nil
	}
	for _, segment := range res.Segments {
		if segment.AvgLogprob < unclear {
			return text, ErrUnclear
		}
		for _, w := range segment.Words {
			if w.Probability < unclearWord && strings.IndexFunc(w.Word, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) >= 0 {
				return text, ErrUnclear
			}
		}
	}

	return text, nil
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

// clean removes what isn't speech, and the phrases Whisper sometimes repeats
// on a short recording ("by milk, by milk, by milk.").
func clean(text string) string {
	text = nonSpeech.ReplaceAllString(text, " ")

	var phrases []string
	last := ""
	for phrase := range strings.SplitAfterSeq(strings.ReplaceAll(text, "\n", ","), ",") {
		for part := range splitSentences(phrase) {
			key := strings.Join(strings.FieldsFunc(strings.ToLower(part), func(r rune) bool {
				return !unicode.IsLetter(r) && !unicode.IsDigit(r)
			}), " ")
			if key == "" || key == last {
				continue
			}
			last = key
			phrases = append(phrases, part)
		}
	}

	words := strings.Fields(strings.Join(phrases, " "))

	return strings.TrimRight(strings.Join(once(words), " "), ", ")
}

// once returns words, or its first part if words is that part said over and
// over ("water the plants water the plants"), as Whisper does on a short
// recording.
func once(words []string) []string {
	key := func(w string) string { return strings.ToLower(strings.TrimRight(w, ".,!?")) }
	for n := 2; n <= len(words)/2; n++ { // one word said twice can be meant: "bye bye"
		if len(words)%n != 0 {
			continue
		}
		repeated := true
		for i := n; i < len(words) && repeated; i++ {
			repeated = key(words[i]) == key(words[i%n])
		}
		if repeated {
			return words[:n]
		}
	}

	return words
}

// splitSentences splits text after each '.', '!' or '?'.
func splitSentences(text string) func(yield func(string) bool) {
	return func(yield func(string) bool) {
		for {
			i := strings.IndexAny(text, ".!?")
			if i < 0 {
				yield(text)
				return
			}
			if !yield(text[:i+1]) {
				return
			}
			text = text[i+1:]
		}
	}
}
