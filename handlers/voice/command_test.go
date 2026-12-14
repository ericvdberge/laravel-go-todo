package voice

import "testing"

func TestParse(t *testing.T) {
	cases := []struct {
		said string
		want command
	}{
		{"buy milk", command{actionAdd, "Buy milk"}},
		{"Add check my email", command{actionAdd, "Check my email"}},
		{"remind me to call mom.", command{actionAdd, "Call mom"}},
		{"I need to renew my passport", command{actionAdd, "Renew my passport"}},
		{"I have to water the plants", command{actionAdd, "Water the plants"}},
		{"I want to learn Go", command{actionAdd, "I want to learn Go"}},
		{"complete buy milk", command{actionComplete, "buy milk"}},
		{"complete todo 'buy milk'", command{actionComplete, "buy milk"}},
		{"Mark the dentist appointment as done", command{actionComplete, "the dentist appointment"}},
		{"I did check my email", command{actionComplete, "check my email"}},
		{"I checked my email", command{actionComplete, "checked my email"}},
		{"I've paid the rent", command{actionComplete, "paid the rent"}},
		{"I paid the rent", command{actionComplete, "paid the rent"}},
		{"check off buy milk", command{actionComplete, "buy milk"}},
		{"Mark buy milk as not done", command{actionReopen, "buy milk"}},
		{"reopen buy milk", command{actionReopen, "buy milk"}},
		{"delete the todo buy milk", command{actionDelete, "buy milk"}},
		{"ik heb de vaatwasser uitgeruimd", command{actionComplete, "de vaatwasser uitgeruimd"}},
		{"ik moet de planten water geven", command{actionAdd, "De planten water geven"}},
		{"complete", command{actionAdd, "Complete"}},
	}
	for _, c := range cases {
		if got := parse(c.said); got != c.want {
			t.Errorf("parse(%q) = %+v, want %+v", c.said, got, c.want)
		}
	}
}
