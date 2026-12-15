package feature_test

import (
	"net/url"
	"os"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
)

// record uploads testdata/command.webm (“Remind me to check my email.”, as
// MediaRecorder records it) for transcription.
func record(t *testing.T, client *laraveltest.Client, fields url.Values) *webtest.Response {
	t.Helper()
	audio, err := os.ReadFile("testdata/command.webm")
	if err != nil {
		t.Fatal(err)
	}

	return client.WithHeader("Accept", "application/json").
		Upload("/voice/transcriptions", fields, webtest.File{Field: "audio", Name: "command.webm", Content: audio})
}

func TestARecordingIsTranscribedByTheSpeechService(t *testing.T) {
	client := tests.New(t)
	create(t, client, &models.Todo{Title: "Buy milk"})
	create(t, client, &models.Todo{Title: "Call the dentist!"})
	create(t, client, &models.Todo{Title: "Water the plants", Completed: true})
	speech := httpclienttest.New(client).Respond("/v1/audio/transcriptions",
		httpclienttest.JSON(map[string]string{"text": " Remind me to check my email. [BLANK_AUDIO]"}))

	record(t, client, url.Values{"language": {"nl-NL"}, "seconds": {"1.4"}}).
		AssertOK().
		AssertExactJSON(map[string]string{"text": "Remind me to check my email."})

	speech.AssertSentCount(1)
	speech.AssertSent(func(req *httpclienttest.Request) bool {
		form := req.Data()
		// 1.4 s is 70 of Whisper's 1500 positions, plus 64 of room.
		return req.HasFile("file", "command.webm") && form["language"] == "nl" && form["audio_ctx"] == "134" && form["response_format"] == "verbose_json" &&
			// The open todos, newest first, help it hear the words in them.
			form["prompt"] == "Call the dentist. Buy milk."
	})
}

func TestTheBrowsersWavRecordingIsAccepted(t *testing.T) {
	client := tests.New(t)
	speech := httpclienttest.New(client).Respond("*", httpclienttest.JSON(map[string]string{"text": "Remind me to check my email."}))
	audio, err := os.ReadFile("testdata/command.wav") // 16 kHz mono, as the todo page records it
	if err != nil {
		t.Fatal(err)
	}

	client.WithHeader("Accept", "application/json").
		Upload("/voice/transcriptions", url.Values{"language": {"en-US"}, "seconds": {"3.2"}}, webtest.File{Field: "audio", Name: "command.wav", Content: audio}).
		AssertOK()

	speech.AssertSent(func(req *httpclienttest.Request) bool { return req.HasFile("file", "command.wav") })
}

func TestWhisperGuessesTheLanguageWhenTheBrowserGivesNone(t *testing.T) {
	client := tests.New(t)
	speech := httpclienttest.New(client).Respond("*", httpclienttest.JSON(map[string]string{"text": "Hallo"}))

	record(t, client, url.Values{"language": {"not a language"}}).AssertOK()

	speech.AssertSent(func(req *httpclienttest.Request) bool {
		_, language := req.Data()["language"]
		_, audioContext := req.Data()["audio_ctx"]
		return !language && !audioContext
	})
}

func TestAnUnclearRecordingIsNotUsed(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).Respond("*", httpclienttest.JSON(map[string]any{
		"text":     "Print the dommer's app.",
		"segments": []map[string]any{{"avg_logprob": -0.07}, {"avg_logprob": -0.62}},
	}))

	record(t, client, nil).
		AssertStatus(422).
		AssertJSONPath("text", "Print the dommer's app.").
		AssertJSONPath("error", "Couldn't hear that clearly, it sounded like “Print the dommer's app.”. Is there a lot of noise or talking? Try again closer to the microphone.")
}

func TestARecordingWithAWordWhisperGuessedIsNotUsed(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).Respond("*", httpclienttest.JSON(map[string]any{
		"text": "Forget about the carotid lessons.",
		"segments": []map[string]any{{"avg_logprob": -0.21, "words": []map[string]any{
			{"word": " Forget", "probability": 0.93}, {"word": " carotid", "probability": 0.11}, {"word": ".", "probability": 0.02},
		}}},
	}))

	record(t, client, nil).AssertStatus(422).AssertJSONPath("text", "Forget about the carotid lessons.")
}

func TestAClearRecordingIsUsed(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).Respond("*", httpclienttest.JSON(map[string]any{
		"text": "Printer inkt bestellen.",
		"segments": []map[string]any{{"avg_logprob": -0.14, "words": []map[string]any{
			{"word": " Printer", "probability": 0.82}, {"word": " inkt", "probability": 0.64}, {"word": ".", "probability": 0.05},
		}}},
	}))

	record(t, client, nil).
		AssertOK().
		AssertExactJSON(map[string]string{"text": "Printer inkt bestellen."})
}

func TestAnUnavailableSpeechServiceIsReported(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).Respond("*", httpclienttest.FailedConnection())

	record(t, client, nil).
		AssertStatus(503).
		AssertJSONPath("error", "Speech recognition is unavailable right now (is the speech service running?). Type your todo instead.")
}

func TestOnlyAudioIsTranscribed(t *testing.T) {
	client := tests.New(t)
	speech := httpclienttest.New(client)

	client.WithHeader("Accept", "application/json").
		Upload("/voice/transcriptions", nil, webtest.FakeImage("audio", "command.png", 10, 10)).
		AssertInvalid("audio")
	client.WithHeader("Accept", "application/json").
		Post("/voice/transcriptions", url.Values{"language": {"en"}}).
		AssertInvalid("audio")

	speech.AssertNothingSent()
}
