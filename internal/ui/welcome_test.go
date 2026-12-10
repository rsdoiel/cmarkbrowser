package ui

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/rsdoiel/cmarkbrowser/internal/render"
)

// P7 of plans/20261204-v008-plan.md: the welcome page of a first start
// (cmarkbrowser DR-0009 items 14 and 21; GitHub issue #4).

func welcomed(t *testing.T, hist string) Model {
	t.Helper()
	m := New("", render.Glamour{Style: "notty"}).WithHistory(hist).WithWelcome()
	m = narrow(m, 100, 40)
	return drive(t, m, m.Init())
}

func TestTheWelcomePageSaysFirstHowToOpenTheMenus(t *testing.T) {
	hist := filepath.Join(t.TempDir(), "history.md")
	m := welcomed(t, hist)
	s := screen(m)
	menu, keys := strings.Index(s, "menu bar"), strings.Index(s, "A few keys")
	if menu < 0 || keys < menu || !strings.Contains(s, "Alt") {
		t.Errorf("order:\n%s", s)
	}
	if len(m.view.Links) < 3 {
		t.Errorf("links: %v", m.view.Links)
	}
	for _, l := range m.view.Links {
		if !strings.HasPrefix(l.URL, "https://") {
			t.Errorf("link %q", l.URL)
		}
	}
	if m.status != "" || m.busy || read(hist) != "" {
		t.Errorf("status %q busy %v history %q", m.status, m.busy, read(hist))
	}
	if strings.Contains(lines(m)[0], "welcome:") {
		t.Errorf("title: %q", lines(m)[0])
	}
}

func TestTheWelcomePageAsksNoSiteForAnything(t *testing.T) {
	m := welcomed(t, "")
	for _, k := range []string{"[", "]"} {
		o, _ := pk(t, m, k)
		if o.busy || o.view != m.view {
			t.Errorf("%s: busy %v %q", k, o.busy, o.status)
		}
	}
	if m.canLookUpTOC() || m.pageOrigin() != "" || m.probeCmd() != nil {
		t.Error("the welcome page has a site")
	}
}

func TestTheWelcomePageIsNotBookmarkedOrEditedButIsSaved(t *testing.T) {
	m := welcomed(t, "")
	file := filepath.Join(t.TempDir(), "bookmarks.md")
	m = m.WithBookmarks(file)
	for key, keys := range map[string][]string{"m": {"m"}, "menu": {"alt+b", "a"}, "e": {"e"}, "edit menu": {"alt+e", "e"}} {
		o, _ := pk(t, m, keys...)
		if !strings.Contains(o.status, "welcome page") || read(file) != "" {
			t.Errorf("%s: %q", key, o.status)
		}
	}
	out := filepath.Join(t.TempDir(), "w.md")
	saveAs(t, m, out)
	if !strings.Contains(read(out), "title: Welcome") || !strings.Contains(read(out), "menu bar") {
		t.Errorf("saved %q", read(out))
	}
}

func TestBackReturnsToTheWelcomePage(t *testing.T) {
	srv := site(t)
	m := welcomed(t, filepath.Join(t.TempDir(), "history.md"))
	m, _ = pk(t, m, "o")
	m = typeIn(t, m, srv.URL+"/a.md")
	m, _ = pk(t, m, "enter")
	m, _ = pk(t, m, "b")
	if m.view.Page.URL != welcomeAddr || !strings.Contains(screen(m), "menu bar") {
		t.Errorf("%q %q", m.view.Page.URL, m.status)
	}
	if got := read(m.histPath); strings.Contains(got, welcomeAddr) || !strings.Contains(got, "/a.md") {
		t.Errorf("history %q", got)
	}
	m, _ = pk(t, m, "f")
	if !strings.HasSuffix(m.view.Page.URL, "/a.md") {
		t.Errorf("forward: %q", m.view.Page.URL)
	}
}

func TestTheWelcomePageFitsANarrowWindow(t *testing.T) {
	for _, w := range []int{24, 40, 80} {
		m := New("", render.Glamour{Style: "notty"}).WithWelcome()
		m = narrow(m, w, 12)
		m = drive(t, m, m.Init())
		for _, l := range lines(m) {
			if n := len([]rune(l)); n > w {
				t.Errorf("w=%d: %d: %q", w, n, l)
			}
		}
	}
}

// A page asked for before the window size is known, and arriving after it, is
// drawn at the window's width.
func TestAPageThatArrivesAfterAResizeFitsTheWindow(t *testing.T) {
	m := New("", render.Glamour{Style: "notty"}).WithWelcome()
	cmd := m.Init() // asked for at the default width
	m = narrow(m, 40, 30)
	m = drive(t, m, cmd)
	// the ends of the sentences, which a page cut at 40 columns loses
	if s := strings.Join(strings.Fields(screen(m)), " "); !strings.Contains(s, "closes.") || !strings.Contains(s, "open a link or an address.") {
		t.Errorf("cut off:\n%s", screen(m))
	}
}
