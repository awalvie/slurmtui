package ui

import (
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
)

// textInput is one line of text that the user types, pastes or clears. The
// filter, the command prompt, the dialog field and the setup form all use
// it, so all text fields take the same keys (docs/ux.md, Bottom line).
type textInput string

var lineBreaks = strings.NewReplacer("\r\n", " ", "\r", " ", "\n", " ")

// edit applies a key: backspace removes the last character, ctrl-u clears
// the text, and a key with text adds it. Other keys change nothing.
func (t textInput) edit(msg tea.KeyPressMsg) textInput {
	switch msg.String() {
	case "backspace":
		return textInput(dropLastRune(string(t)))
	case "ctrl+u":
		return ""
	}
	return t + textInput(msg.Text)
}

// paste adds pasted text. The field holds one line, so each line break
// becomes a space.
func (t textInput) paste(text string) textInput {
	return t + textInput(lineBreaks.Replace(text))
}

func dropLastRune(s string) string {
	_, size := utf8.DecodeLastRuneInString(s)
	return s[:len(s)-size]
}
