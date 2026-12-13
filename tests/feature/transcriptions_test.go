package feature_test

import (
	"encoding/binary"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/services"
	"app/tests"
)

// clip is a short silent clip in the format the page sends: 16 kHz mono WAV.
func clip() webtest.File {
	samples := make([]byte, 16000*2) // one second of 16-bit silence
	wav := []byte("RIFF")
	wav = binary.LittleEndian.AppendUint32(wav, uint32(36+len(samples)))
	wav = append(wav, "WAVEfmt "...)
	wav = binary.LittleEndian.AppendUint32(wav, 16)    // fmt chunk size
	wav = binary.LittleEndian.AppendUint16(wav, 1)     // PCM
	wav = binary.LittleEndian.AppendUint16(wav, 1)     // mono
	wav = binary.LittleEndian.AppendUint32(wav, 16000) // sample rate
	wav = binary.LittleEndian.AppendUint32(wav, 32000) // byte rate
	wav = binary.LittleEndian.AppendUint16(wav, 2)     // block align
	wav = binary.LittleEndian.AppendUint16(wav, 16)    // bits per sample
	wav = append(wav, "data"...)
	wav = binary.LittleEndian.AppendUint32(wav, uint32(len(samples)))
	wav = append(wav, samples...)

	return webtest.File{Field: "audio", Name: "clip.wav", Content: wav}
}

// speaches points the app's Transcriber at a stand-in for the `transcription`
// container. The openai-go client sends its own requests, so httpclienttest
// can't fake them.
func speaches(t *testing.T, client *laraveltest.Client, handler http.HandlerFunc) {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	services.From(client.Context()).Transcriber = &services.Transcriber{
		Client: openai.NewClient(option.WithBaseURL(server.URL+"/v1"), option.WithAPIKey("test"), option.WithMaxRetries(0)),
		Model:  services.DefaultTranscriptionModel,
	}
}

func TestADictatedClipIsTranscribed(t *testing.T) {
	client := tests.New(t)
	var got url.Values
	speaches(t, client, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/audio/transcriptions" || r.ParseMultipartForm(1<<20) != nil || r.MultipartForm.File["file"] == nil {
			http.NotFound(w, r)
			return
		}
		got = r.MultipartForm.Value
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"text": " Melk kopen\n"})
	})

	client.WithHeader("Accept", "application/json").
		Upload("/transcriptions", url.Values{"language": {"nl"}}, clip()).
		AssertOK().
		AssertJSON(map[string]any{"text": "Melk kopen"})

	if got.Get("model") != services.DefaultTranscriptionModel || got.Get("language") != "nl" || got.Get("response_format") != "json" {
		t.Errorf("sent %v", got)
	}
}

func TestAutoLetsTheModelDetectTheLanguage(t *testing.T) {
	client := tests.New(t)
	var got url.Values
	speaches(t, client, func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseMultipartForm(1 << 20)
		got = r.MultipartForm.Value
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"text": "Buy milk"})
	})

	client.WithHeader("Accept", "application/json").
		Upload("/transcriptions", url.Values{"language": {"auto"}}, clip()).
		AssertOK()

	if _, sent := got["language"]; sent {
		t.Errorf("sent language %q, want none", got.Get("language"))
	}
}

func TestATranscriptionNeedsAWavClipAndAKnownLanguage(t *testing.T) {
	client := tests.New(t)
	called := false
	speaches(t, client, func(http.ResponseWriter, *http.Request) { called = true })

	client.WithHeader("Accept", "application/json").
		Upload("/transcriptions", url.Values{"language": {"klingon"}}, webtest.FakeFile("audio", "clip.wav", 1)).
		AssertInvalid("audio", "language")

	if called {
		t.Error("the transcription service was called")
	}
}

func TestATranscriptionIsUnavailableUntilTheModelIsInstalled(t *testing.T) {
	client := tests.New(t)
	speaches(t, client, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"detail":"Model 'Systran/faster-whisper-base' is not installed locally."}`))
	})

	client.WithHeader("Accept", "application/json").
		Upload("/transcriptions", url.Values{"language": {"nl"}}, clip()).
		AssertServiceUnavailable()
}

func TestATranscriptionIsUnavailableWhenTheServiceIsDown(t *testing.T) {
	client := tests.New(t)
	speaches(t, client, func(http.ResponseWriter, *http.Request) {})
	services.From(client.Context()).Transcriber.Client = openai.NewClient(
		option.WithBaseURL("http://127.0.0.1:1/v1"), option.WithAPIKey("test"), option.WithMaxRetries(0))

	client.WithHeader("Accept", "application/json").
		Upload("/transcriptions", url.Values{"language": {"en"}}, clip()).
		AssertServiceUnavailable()
}

func TestTheTranscriptionModelIsInstalledByItsID(t *testing.T) {
	client := tests.New(t)
	var path string
	speaches(t, client, func(w http.ResponseWriter, r *http.Request) {
		path = r.Method + " " + r.URL.Path
		w.WriteHeader(http.StatusCreated) // already there
		_, _ = w.Write([]byte("Model 'Systran/faster-whisper-base' already exists"))
	})

	if err := services.From(client.Context()).Transcriber.Install(client.Context()); err != nil {
		t.Fatal(err)
	}
	if path != "POST /v1/models/Systran/faster-whisper-base" {
		t.Errorf("sent %s", path)
	}
}
