package services

import "testing"

func TestCleanKeepsOnlyTheSpeech(t *testing.T) {
	tests := map[string]string{
		" Remind me to check my email.\n":                 "Remind me to check my email.",
		" [BLANK_AUDIO]":                                  "",
		"(music) Call mom. [INAUDIBLE]":                   "Call mom.",
		"by milk, by milk, by milk, by milk.":             "by milk",
		" By Milt.\n By Milt.":                            "By Milt.",
		"water the plants water the plants":               "water the plants",
		"Bye bye.":                                        "Bye bye.",
		"Buy milk. Buy bread.":                            "Buy milk. Buy bread.",
		"Ik heb de huur overgemaakt.":                     "Ik heb de huur overgemaakt.",
		"Oops, I didn't actually call the dentist, oops.": "Oops, I didn't actually call the dentist, oops.",
	}
	for in, want := range tests {
		if got := clean(in); got != want {
			t.Errorf("clean(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestAudioContextCoversTheRecording(t *testing.T) {
	for seconds, want := range map[float64]int{1.4: 134, 3.3: 229, 30: 1500, 60: 1500} {
		if got := AudioContext(seconds); got != want {
			t.Errorf("AudioContext(%v) = %d, want %d", seconds, got, want)
		}
	}
}
