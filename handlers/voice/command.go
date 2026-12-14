package voice

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

type action string

const (
	actionAdd      action = "add"
	actionComplete action = "complete"
	actionReopen   action = "reopen"
	actionDelete   action = "delete"
)

// command is a spoken sentence, understood: what to do, and to which todo
// (for add, the new todo's title).
type command struct {
	Action  action
	Subject string
}

// phrase is a way to start a command, in lower case. The words after it are
// the subject.
type phrase struct {
	words  string
	action action
}

// phrases are tried longest first, so "I have to" wins over "I have".
var phrases = sortedPhrases([]phrase{
	// Adding. Anything that isn't a command is added too.
	{words: "add", action: actionAdd},
	{words: "add todo", action: actionAdd},
	{words: "add a todo", action: actionAdd},
	{words: "new todo", action: actionAdd},
	{words: "create todo", action: actionAdd},
	{words: "create a todo", action: actionAdd},
	{words: "remind me to", action: actionAdd},
	{words: "i need to", action: actionAdd},
	{words: "i have to", action: actionAdd},
	{words: "i must", action: actionAdd},
	{words: "i should", action: actionAdd},
	{words: "don't forget to", action: actionAdd},
	{words: "nieuwe todo", action: actionAdd},
	{words: "ik moet", action: actionAdd},

	// Completing.
	{words: "complete", action: actionComplete},
	{words: "completed", action: actionComplete},
	{words: "finish", action: actionComplete},
	{words: "finished", action: actionComplete},
	{words: "done", action: actionComplete},
	{words: "mark", action: actionComplete},
	{words: "check off", action: actionComplete},
	{words: "tick off", action: actionComplete},
	{words: "cross off", action: actionComplete},
	{words: "done with", action: actionComplete},
	{words: "i'm done with", action: actionComplete},
	{words: "i am done with", action: actionComplete},
	{words: "i did", action: actionComplete},
	{words: "i have", action: actionComplete},
	{words: "i've", action: actionComplete},
	{words: "i just", action: actionComplete},
	{words: "i already", action: actionComplete},
	{words: "i finished", action: actionComplete},
	{words: "i completed", action: actionComplete},
	{words: "i'm done", action: actionComplete},
	{words: "ik heb", action: actionComplete},
	{words: "vink af", action: actionComplete},
	{words: "klaar met", action: actionComplete},

	// Reopening.
	{words: "uncheck", action: actionReopen},
	{words: "reopen", action: actionReopen},
	{words: "undo", action: actionReopen},
	{words: "heropen", action: actionReopen},

	// Deleting.
	{words: "delete", action: actionDelete},
	{words: "remove", action: actionDelete},
	{words: "verwijder", action: actionDelete},
})

// suffixes end a completing sentence ("mark the milk as done") without
// being part of the subject. A reopening suffix turns it around: "mark the
// milk as not done".
var (
	doneSuffixes   = []string{"as done", "as complete", "as completed", "as finished", "done", "off", "af", "als klaar", "als gedaan"}
	reopenSuffixes = []string{"as not done", "as undone", "as open", "as todo", "as incomplete", "as not completed"}
)

// fillers start a subject without naming the todo: "complete the todo buy milk".
var fillers = []string{"the todo", "my todo", "todo", "the task", "my task", "task", "that i", "that", "to"}

// pastTense are the verbs, besides those ending in -ed, that tell "I paid
// the rent" (done) from "I want to pay the rent".
var pastTense = []string{
	"did", "made", "paid", "bought", "took", "got", "sent", "wrote", "went", "read", "ran", "brought",
	"gave", "had", "put", "rang", "told", "met", "found", "fed", "swept", "built", "sold", "left",
}

// parse understands a spoken sentence.
func parse(transcript string) command {
	words := strings.Fields(strings.TrimRightFunc(transcript, func(r rune) bool { return unicode.IsPunct(r) || unicode.IsSpace(r) }))

	for _, p := range phrases {
		n := len(strings.Fields(p.words))
		if !hasPrefix(words, p.words) || len(words) == n {
			continue
		}
		cmd := command{Action: p.action, Subject: strings.Join(words[n:], " ")}
		if cmd.Action == actionComplete {
			cmd = trimSuffixes(cmd)
		}
		cmd.Subject = trimFillers(cmd.Subject)
		if cmd.Subject != "" {
			return tidy(cmd)
		}
	}

	// "I checked my email", "I paid the rent": something already done.
	if len(words) > 2 && strings.EqualFold(words[0], "i") && isPastTense(words[1]) {
		return tidy(command{Action: actionComplete, Subject: strings.Join(words[1:], " ")})
	}

	return tidy(command{Action: actionAdd, Subject: strings.Join(words, " ")})
}

func trimSuffixes(cmd command) command {
	for _, s := range reopenSuffixes {
		if rest, ok := cutSuffix(cmd.Subject, s); ok {
			return command{Action: actionReopen, Subject: rest}
		}
	}
	for _, s := range doneSuffixes {
		if rest, ok := cutSuffix(cmd.Subject, s); ok {
			return command{Action: cmd.Action, Subject: rest}
		}
	}

	return cmd
}

func trimFillers(subject string) string {
	words := strings.Fields(subject)
	for _, f := range fillers {
		if hasPrefix(words, f) && len(words) > len(strings.Fields(f)) {
			return strings.Join(words[len(strings.Fields(f)):], " ")
		}
	}

	return subject
}

// tidy drops quotes around the subject, and capitalizes a new todo's title.
func tidy(cmd command) command {
	cmd.Subject = strings.Trim(cmd.Subject, ` "'“”‘’`)
	if cmd.Action == actionAdd && cmd.Subject != "" {
		first, size := utf8.DecodeRuneInString(cmd.Subject)
		cmd.Subject = string(unicode.ToUpper(first)) + cmd.Subject[size:]
	}

	return cmd
}

// hasPrefix reports whether words start with the phrase, ignoring case.
func hasPrefix(words []string, phrase string) bool {
	want := strings.Fields(phrase)
	if len(words) < len(want) {
		return false
	}
	for i, w := range want {
		if !strings.EqualFold(strings.Trim(words[i], ",.:"), w) {
			return false
		}
	}

	return true
}

// cutSuffix removes a whole-word suffix, ignoring case.
func cutSuffix(subject, suffix string) (string, bool) {
	words, want := strings.Fields(subject), strings.Fields(suffix)
	if len(words) <= len(want) {
		return subject, false
	}
	tail := words[len(words)-len(want):]
	for i, w := range want {
		if !strings.EqualFold(tail[i], w) {
			return subject, false
		}
	}

	return strings.Join(words[:len(words)-len(want)], " "), true
}

func isPastTense(word string) bool {
	word = strings.ToLower(word)

	return (len(word) > 3 && strings.HasSuffix(word, "ed")) || slices.Contains(pastTense, word)
}

func sortedPhrases(ps []phrase) []phrase {
	slices.SortStableFunc(ps, func(a, b phrase) int {
		return len(strings.Fields(b.words)) - len(strings.Fields(a.words))
	})

	return ps
}
