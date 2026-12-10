package ui

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/rsdoiel/cmarkbrowser/internal/render"
)

// P3 of plans/20261204-v008-plan.md: View, Reload and View, View Source
// (cmarkbrowser DR-0009 item 11).

type changing struct {
	mu    sync.Mutex
	body  string
	fail  bool
	asked int
}

func (c *changing) set(body string, fail bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.body, c.fail = body, fail
}

func changingPage(t *testing.T, body string) (*changing, Model) {
	t.Helper()
	c := &changing{body: body}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.mu.Lock()
		defer c.mu.Unlock()
		if r.URL.Path != "/p.md" {
			http.NotFound(w, r)
			return
		}
		c.asked++
		if c.fail {
			http.Error(w, "no", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/markdown")
		fmt.Fprint(w, c.body)
	}))
	t.Cleanup(srv.Close)
	m := New(srv.URL+"/p.md", render.Glamour{Style: "notty"})
	m = drive(t, m, m.Init())
	return c, narrow(m, 80, 12)
}

var longBody = "# One\n\n" + strings.Repeat("filler line\n\n", 40)

func TestReloadFetchesAgainAndKeepsThePlace(t *testing.T) {
	c, m := changingPage(t, longBody+"old end\n")
	m, _ = pk(t, m, "pgdown")
	at, n, off := m.idx, len(m.hist), m.vp.YOffset()
	if off == 0 {
		t.Fatal("did not scroll")
	}
	c.set(longBody+"new end\n", false)
	m, _ = pk(t, m, "alt+v", "r")
	if c.asked != 2 || !strings.Contains(m.view.Page.Body, "new end") {
		t.Errorf("asked %d times; body not new", c.asked)
	}
	if m.idx != at || len(m.hist) != n || m.vp.YOffset() != off {
		t.Errorf("history %d of %d, offset %d; was %d of %d, %d", m.idx, len(m.hist), m.vp.YOffset(), at, n, off)
	}
}

func TestAFailedReloadKeepsThePageShown(t *testing.T) {
	c, m := changingPage(t, "# Kept\n\nstill here\n")
	c.set("", true)
	m, _ = pk(t, m, "alt+v", "r")
	if !strings.Contains(screen(m), "still here") || m.status == "" || len(m.hist) != 1 {
		t.Errorf("status %q history %d:\n%s", m.status, len(m.hist), screen(m))
	}
}

func TestReloadReadsALocalFileAgain(t *testing.T) {
	f := filepath.Join(t.TempDir(), "a.md")
	os.WriteFile(f, []byte("# before\n"), 0o644)
	m := New(f, render.Glamour{Style: "notty"}).WithLocalStart()
	m = narrow(drive(t, m, m.Init()), 80, 12)
	os.WriteFile(f, []byte("# after\n"), 0o644)
	m, _ = pk(t, m, "alt+v", "r")
	if !strings.Contains(screen(m), "after") || len(m.hist) != 1 {
		t.Errorf("not read again:\n%s", screen(m))
	}
}

func TestViewSourceShowsTheMarkdownAndTogglesBack(t *testing.T) {
	_, m := changingPage(t, "---\ntitle: Front\n---\n# Head\n\nA [link](b.md) and **bold**.\n")
	page := screen(m)
	at, n := m.idx, len(m.hist)
	s, _ := pk(t, m, "alt+v", "s")
	for _, want := range []string{"title: Front", "# Head", "[link](b.md)", "**bold**", "q or Esc close"} {
		if !strings.Contains(screen(s), want) {
			t.Errorf("the source lacks %q:\n%s", want, screen(s))
		}
	}
	if s.idx != at || len(s.hist) != n {
		t.Error("the source is in the history")
	}
	for _, keys := range [][]string{{"q"}, {"esc"}, {"alt+v", "s"}, {":", "esc", "esc"}} {
		back, quit := pk(t, s, keys...)
		if quit || back.infoOpen() || back.menuOpen() || screen(back) != page {
			t.Errorf("%v: quit=%v info=%v:\n%s", keys, quit, back.infoOpen(), screen(back))
		}
	}
}

func TestAMenuRowFromTheSourceViewActsOnThePage(t *testing.T) {
	c, m := changingPage(t, "# Head\n")
	s, _ := pk(t, m, "alt+v", "s")
	o, _ := pk(t, s, ":")
	if !o.menuOpen() || !strings.Contains(bar(o), "[File]") || !strings.Contains(screen(o), "Open URL") {
		t.Fatalf("no menu over the source:\n%s", screen(o))
	}
	r, _ := pk(t, s, "alt+v", "r")
	if r.infoOpen() || c.asked != 2 {
		t.Errorf("Reload from the source: info=%v asked=%d", r.infoOpen(), c.asked)
	}
	a, _ := pk(t, s, "alt+f", "o")
	if a.infoOpen() || !a.addrPrompt {
		t.Errorf("Open URL from the source: info=%v prompt=%v", a.infoOpen(), a.addrPrompt)
	}
}

func TestViewSourceShowsControlCharactersHarmlessly(t *testing.T) {
	_, m := changingPage(t, "# H\r\n\r\ntab\there \x1b[31mred\x07 \u202eevil lone\rreturn\r\n"+strings.Repeat("x", 100)+"END\r\n")
	s, _ := pk(t, m, "alt+v", "s")
	raw := s.View().Content
	for _, bad := range []string{"\x1b[31m", "\x07", "\u202e", "\r", "\t"} {
		if strings.Contains(raw, bad) {
			t.Errorf("%q reaches the terminal", bad)
		}
	}
	for _, want := range []string{"tab    here", "^[[31mred^G", "<U+202E>evil", "lone^Mreturn", "END"} {
		if !strings.Contains(plain(raw), want) {
			t.Errorf("lacks %q:\n%s", want, plain(raw))
		}
	}
}

func TestViewSourceAndReloadAreGreyedWithAReason(t *testing.T) {
	_, m := changingPage(t, "# H\n")
	m.view.Page.Reader = true
	o, _ := pk(t, m, "alt+v")
	if r := rowOf(o, "View Source"); !strings.Contains(r, "a reader view has no Markdown source") {
		t.Errorf("row %q", r)
	}
	m.view.Page.Reader, m.view.Page.Raw = false, ""
	o, _ = pk(t, m, "alt+v")
	if r := rowOf(o, "View Source"); !strings.Contains(r, "no source to show") {
		t.Errorf("row %q", r)
	}
	m.busy = true
	o, _ = pk(t, m, "alt+v")
	if r := rowOf(o, "Reload"); !strings.Contains(r, "a page is loading") {
		t.Errorf("row %q", r)
	}
}
