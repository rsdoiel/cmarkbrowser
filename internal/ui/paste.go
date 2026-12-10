package ui

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// pasted adds pasted text to the open text prompt, without its line breaks and
// control characters, so a paste never presses Enter and cannot steer the
// terminal. Anywhere else, a (y/n) question and a menu included, it does
// nothing: pasted text is never keys. The log gets the length, not the text.
func (m Model) pasted(text string) Model {
	var into *string
	switch {
	case m.info.up || m.menu.up || m.conf.up || m.ask.up:
		return m
	case m.svcPrompt:
		into = &m.svc
	case m.sitePrompt:
		into = &m.siteText
	case m.findPrompt:
		into = &m.find
	case m.addrPrompt:
		into = &m.addr
	case m.prompt:
		into = &m.query
	default:
		return m
	}
	text = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == ' ' || r == ' ' {
			return -1
		}
		return r
	}, text)
	m.log.Event("paste", "n", utf8.RuneCountInString(text))
	*into += text
	return m
}
