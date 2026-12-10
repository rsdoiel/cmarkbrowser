package ui

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/rsdoiel/markdownweb/debuglog"
)

// P1 of plans/20261204-v008-plan.md: a paste goes into the open text prompt,
// and nowhere else.

func paste(t *testing.T, m Model, text string) Model {
	t.Helper()
	next, cmd := m.Update(tea.PasteMsg{Content: text})
	return drive(t, next.(Model), cmd)
}

// every text prompt, by the way it is opened.
func textPrompts() map[string]func(*testing.T, Model) Model {
	on := func(target string) func(*testing.T, Model) Model {
		return func(_ *testing.T, m Model) Model { return m.openSearchOn(target, "") }
	}
	keys := func(k string) func(*testing.T, Model) Model {
		return func(t *testing.T, m Model) Model { return press(t, m, k) }
	}
	return map[string]func(*testing.T, Model) Model{
		"address":      keys("o"),
		"page search":  keys("/"),
		"index sets":   on(targetLibrary),
		"service":      on(targetService),
		"site's index": on(targetSite),
	}
}

// typed is what the open prompt holds.
func typed(m Model) string {
	if m.addrPrompt {
		return m.addr
	}
	return m.searchText()
}

func TestAPasteGoesIntoEveryTextPrompt(t *testing.T) {
	for name, openPrompt := range textPrompts() {
		t.Run(name, func(t *testing.T) {
			m, _ := open(t)
			m = press(t, openPrompt(t, m), "a")
			m = paste(t, m, "bc d")
			if got := typed(m); got != "abc d" {
				t.Errorf("prompt holds %q, want %q", got, "abc d")
			}
		})
	}
}

// An address loses its line breaks, so a wrapped one is whole again; in a
// search they are spaces, so the words on either side stay two words.
func TestAPasteLosesLineBreaksAndControlCharacters(t *testing.T) {
	const dirty = "\none\r\ntwo\nthree\tfour\x1b[31m\x00\x7f\u0085\u2028é five\r\n"
	for name, openPrompt := range textPrompts() {
		t.Run(name, func(t *testing.T) {
			want := "one two three four[31m é five"
			if name == "address" {
				want = "onetwothreefour[31mé five"
			}
			m, _ := open(t)
			m = paste(t, openPrompt(t, m), dirty)
			if got := typed(m); got != want {
				t.Errorf("prompt holds %q, want %q", got, want)
			}
		})
	}
}

func TestAPastedAddressOpensWithEnter(t *testing.T) {
	m, base := open(t)
	m = paste(t, press(t, m, "o"), base+"/b.md\n")
	if !m.addrPrompt {
		t.Fatal("the paste closed the prompt: its line break must not count as Enter")
	}
	m = press(t, m, "enter")
	if got := m.view.Page.URL; got != base+"/b.md" {
		t.Errorf("at %q", got)
	}
}

func TestAPasteWithNoPromptDoesNothing(t *testing.T) {
	m, base := open(t)
	for _, text := range []string{"q", "2\n", "o", ":", "S"} {
		m = paste(t, m, text)
	}
	if m.view.Page.URL != base+"/a.md" || m.num != "" || m.addrPrompt || m.menu.up || m.searchText() != "" {
		t.Errorf("a paste acted as keys: %q num %q menu %v", m.view.Page.URL, m.num, m.menu.up)
	}
}

func TestAPasteInAMenuDoesNothing(t *testing.T) {
	m, _ := open(t)
	m = press(t, m, ":")
	before := m.View().Content
	m = paste(t, m, "q")
	if !m.menu.up || m.View().Content != before {
		t.Error("a paste changed the menu")
	}
}

func TestAPasteDoesNotAnswerAQuestion(t *testing.T) {
	m, _ := open(t)
	m.conf = confState{up: true, text: "delete it? (y/n)", no: "kept"}
	if got := paste(t, m, "y"); !got.conf.up {
		t.Error("a paste answered a confirmation")
	}
	m.conf = confState{}
	m.ask = askState{up: true, host: "example.org", origin: "https://example.org", query: "x"}
	if got := paste(t, m, "y"); !got.ask.up || len(got.allowed) != 0 {
		t.Error("a paste allowed another origin")
	}
}

func TestAPasteIsLoggedByLengthNotContent(t *testing.T) {
	evs := pasteSession(t, "secret words")
	got := eventsNamed(evs, "paste")
	if len(got) != 1 || got[0]["n"] != float64(12) {
		t.Fatalf("paste events %v", got)
	}
	for _, e := range evs {
		for _, v := range e {
			if s, ok := v.(string); ok && strings.Contains(s, "secret") {
				t.Errorf("the log holds what was pasted: %v", e)
			}
		}
	}
}

// pasteSession is debugSession with one paste into the address prompt.
func pasteSession(t *testing.T, text string) []map[string]any {
	t.Helper()
	m, _ := open(t)
	var buf bytes.Buffer
	m = m.WithDebug(debuglog.New(&buf))
	paste(t, press(t, m, "o"), text)
	var evs []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		var e map[string]any
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			t.Fatalf("not JSON: %q", line)
		}
		evs = append(evs, e)
	}
	return evs
}
