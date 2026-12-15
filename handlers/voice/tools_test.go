package voice

import "testing"

func TestSharesWord(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"Huur overmaken", "Ik heb de huur overgemaakt.", true},
		{"Call grandma", "I called Grandma!", true},
		{"Renew the gym membership", "Forget about the karate lessons", false},
		{"Walk the dog", "the dog is fed", false}, // words of 3 letters don't count
	} {
		if got := sharesWord(c.a, c.b); got != c.want {
			t.Errorf("sharesWord(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestCleanTitle(t *testing.T) {
	for in, want := range map[string]string{
		"Brood kopen [open]": "Brood kopen",
		" Buy milk [done] ":  "Buy milk",
		"Buy milk":           "Buy milk",
		"Read [open] source": "Read [open] source",
	} {
		if got := cleanTitle(in); got != want {
			t.Errorf("cleanTitle(%q) = %q, want %q", in, got, want)
		}
	}
}
