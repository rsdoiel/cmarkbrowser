package ui

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// breaks are what separates lines and words in pasted text.
var breaks = strings.NewReplacer("\r\n", " ", "\r", " ", "\n", " ", "\t", " ", "\u2028", " ", "\u2029", " ")

// pasted adds pasted text to the open text prompt without control characters,
// so a paste never presses Enter and cannot steer the terminal. Line breaks and
// tabs are dropped from an address, which may have been wrapped, and are spaces
// in a search, whose words must stay apart; those at either end go. Anywhere else, a (y/n) question and a menu included, it does
// nothing: pasted text is never keys. The log gets the length, not the text.
func (m Model) pasted(text string) Model {
	var into *string
	if m.dlg.up && !m.menu.up {
		return m.dialogPaste(text)
	}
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
	case m.pathKind != "":
		into, m.pathHint = &m.pathText, ""
	case m.prompt:
		into = &m.query
	default:
		return m
	}
	text = strings.Trim(text, "\r\n\t\u2028\u2029")
	if into != &m.addr && into != &m.pathText {
		text = breaks.Replace(text)
	}
	text = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
			return -1
		}
		return r
	}, text)
	m.log.Event("paste", "n", utf8.RuneCountInString(text))
	*into += text
	return m
}
