package feature_test

import (
	"encoding/binary"
	"net/url"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/webtest"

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

func TestADictatedClipIsTranscribed(t *testing.T) {
	client := tests.New(t)
	whisper := httpclienttest.New(client).
		Respond("*/inference", httpclienttest.JSON(map[string]string{"text": " Melk kopen\n"}))

	client.WithHeader("Accept", "application/json").
		Upload("/transcriptions", url.Values{"language": {"nl"}}, clip()).
		AssertOK().
		AssertJSON(map[string]any{"text": "Melk kopen"})

	whisper.AssertSent(func(req *httpclienttest.Request) bool {
		return req.HasFile("file", "clip.wav") && req.Data()["language"] == "nl"
	})
}

func TestATranscriptionNeedsAWavClipAndAKnownLanguage(t *testing.T) {
	client := tests.New(t)
	whisper := httpclienttest.New(client)

	client.WithHeader("Accept", "application/json").
		Upload("/transcriptions", url.Values{"language": {"klingon"}}, webtest.FakeFile("audio", "clip.wav", 1)).
		AssertInvalid("audio", "language")

	whisper.AssertNothingSent()
}

func TestATranscriptionIsUnavailableWhileTheModelLoads(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).Respond("*/inference", httpclienttest.Status(503))

	client.WithHeader("Accept", "application/json").
		Upload("/transcriptions", url.Values{"language": {"auto"}}, clip()).
		AssertServiceUnavailable()
}

func TestATranscriptionIsUnavailableWhenTheServiceIsDown(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).Respond("*/inference", httpclienttest.FailedConnection())

	client.WithHeader("Accept", "application/json").
		Upload("/transcriptions", url.Values{"language": {"en"}}, clip()).
		AssertServiceUnavailable()
}
