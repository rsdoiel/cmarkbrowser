package ui

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/rsdoiel/cmarkbrowser/internal/render"
)

// Cancel and progress (plans/20261204-v008-plan.md, P8): a page load, search,
// download, refresh or build runs under its own context, Esc cancels it, what
// is on disk stays as it was, and a download or build says how far it is.

// gate holds every request the match picks until the client gives it up.
type gate struct {
	hit  chan struct{}
	shut atomic.Bool
}

func holdAt(srv *httptest.Server, match func(path string) bool) *gate {
	g := &gate{hit: make(chan struct{}, 100)}
	g.shut.Store(true)
	next := srv.Config.Handler
	srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if g.shut.Load() && match(r.URL.Path) {
			g.hit <- struct{}{}
			select {
			case <-r.Context().Done():
				return
			case <-time.After(10 * time.Second): // nothing cancelled it
			}
		}
		next.ServeHTTP(w, r)
	})
	return g
}

// begin presses a key, runs the command it starts in the background and waits
// until its held request has arrived.
func begin(t *testing.T, m Model, g *gate, k string) (Model, <-chan tea.Msg) {
	t.Helper()
	next, cmd := m.Update(keyOf(k))
	m = next.(Model)
	if cmd == nil {
		t.Fatalf("%q started nothing (status %q)", k, m.status)
	}
	ch := make(chan tea.Msg, 1)
	go func() { ch <- cmd() }()
	select {
	case <-g.hit:
	case <-time.After(5 * time.Second):
		t.Fatalf("no request arrived after %q (status %q)", k, m.status)
	}
	return m, ch
}

// finish waits for the command to end and gives its answer to the model.
func finish(t *testing.T, m Model, ch <-chan tea.Msg) Model {
	t.Helper()
	select {
	case msg := <-ch:
		next, cmd := m.Update(msg)
		if cmd != nil {
			t.Fatalf("a cancelled command started another (status %q)", next.(Model).status)
		}
		return next.(Model)
	case <-time.After(5 * time.Second):
		t.Fatal("the command was not cancelled")
	}
	return m
}

func onFiles(p string) bool {
	return strings.HasPrefix(p, "/cmarkfind/") && !strings.HasSuffix(p, "manifest.json")
}

func TestEscCancelsAPageLoadAndKeepsThePage(t *testing.T) {
	srv := site(t)
	g := holdAt(srv, func(p string) bool { return p == "/b.md" })
	m := New(srv.URL+"/a.md", render.Glamour{Style: "notty"})
	m = narrow(drive(t, m, m.Init()), 80, 24)
	m, _ = pk(t, m, "1")
	m, ch := begin(t, m, g, "enter")
	if !strings.Contains(lines(m)[len(lines(m))-1], "Esc cancels") {
		t.Errorf("footer while loading: %q", lines(m)[len(lines(m))-1])
	}
	m, _ = pk(t, m, "esc")
	if m.busy || !strings.Contains(m.status, "cancelled") {
		t.Errorf("after Esc: busy %v status %q", m.busy, m.status)
	}
	m = finish(t, m, ch)
	if m.view.Page.URL != srv.URL+"/a.md" || len(m.hist) != 1 || !strings.Contains(m.status, "cancelled") {
		t.Errorf("page %s, history %d, status %q", m.view.Page.URL, len(m.hist), m.status)
	}
	g.shut.Store(false)
	m, _ = pk(t, m, "1", "enter")
	if m.view.Page.URL != srv.URL+"/b.md" {
		t.Errorf("the link does not load afterwards: %q", m.status)
	}
}

func TestACancelledTableOfContentsLookupIsAskedAgain(t *testing.T) {
	srv, _ := tocUISite(t)
	g := holdAt(srv, func(p string) bool { return strings.HasSuffix(p, "toc.opml") })
	m := openTOC(t, srv, "/p/b.md")
	m, ch := begin(t, m, g, "]")
	m, _ = pk(t, m, "esc")
	m = finish(t, m, ch)
	g.shut.Store(false)
	m, _ = pk(t, m, "]")
	if m.view.Page.URL == srv.URL+"/p/b.md" {
		t.Errorf("no next page after a cancelled lookup: %q", m.status)
	}
}

func TestEscCancelsADownloadAndTheIndexSetsAreUnchanged(t *testing.T) {
	s := newPubSiteIndexed(t, nil, false)
	g := holdAt(s.Server, onFiles)
	m, db := libraryAt(t, s)
	m = openSub(t, m)
	m, _ = pk(t, m, "d")
	before := setsOf(t, db)
	m, ch := begin(t, m, g, "y")
	m, _ = pk(t, m, "esc")
	if !strings.Contains(m.status, "cancelling") {
		t.Errorf("after Esc: %q", m.status)
	}
	m = finish(t, m, ch)
	if m.busy || !strings.Contains(m.status, "download cancelled") || !strings.Contains(m.status, "unchanged") {
		t.Errorf("busy %v status %q", m.busy, m.status)
	}
	if after := setsOf(t, db); len(after) != len(before) || after[keySet(s)] != "" {
		t.Errorf("sets %v, before %v", after, before)
	}
	if strings.Contains(lines(m)[len(lines(m))-1], "Esc cancels") {
		t.Errorf("the footer still offers to cancel: %q", lines(m)[len(lines(m))-1])
	}
}

func TestEscUndoesTheFocusBeforeItCancelsADownload(t *testing.T) {
	s := newPubSiteIndexed(t, nil, false)
	g := holdAt(s.Server, onFiles)
	m, _ := libraryAt(t, s)
	m = openSub(t, m)
	m, _ = pk(t, m, "d")
	m, ch := begin(t, m, g, "y")
	m.focus = 1
	m, _ = pk(t, m, "esc")
	if m.focus != 0 || strings.Contains(m.status, "cancel") {
		t.Fatalf("first Esc: focus %d status %q", m.focus, m.status)
	}
	m, _ = pk(t, m, "esc")
	finish(t, m, ch)
}

func TestADownloadSaysFilesAndBytesAsItGoes(t *testing.T) {
	s := newPubSiteIndexed(t, nil, false)
	m, _ := libraryAt(t, s)
	var said []string
	var at Model
	m = m.WithNotify(func(msg tea.Msg) {
		next, _ := at.Update(msg)
		said = append(said, next.(Model).status)
	})
	m = openSub(t, m)
	m, _ = pk(t, m, "d")
	at = m
	m, _ = pk(t, m, "y")
	if len(said) == 0 {
		t.Fatalf("nothing was said (status %q)", m.status)
	}
	last := said[len(said)-1]
	if !strings.Contains(last, " of ") || !strings.Contains(last, "files") || !(strings.Contains(last, "bytes") || strings.Contains(last, "KiB")) {
		t.Errorf("progress %q", last)
	}
	if !strings.HasPrefix(last, "downloading: ") || !strings.Contains(last[:min(len(last), 39)], " files") {
		t.Errorf("a narrow window cuts the counts off: %q", last)
	}
}

func TestEscCancelsARefreshAndKeepsTheHeldCopy(t *testing.T) {
	s := newPubSite(t, nil, false)
	s.publishAt(t, pubDocs(s.URL), 1)
	g := holdAt(s.Server, onFiles)
	g.shut.Store(false)
	m, db := libraryAt(t, s)
	store(t, db, s, "mirror")
	s.publishAt(t, append(pubDocs(s.URL), indexDoc(s.URL+"/new.md", "New page", "a brand new river page")), 2)
	m, _ = pk(t, m, "alt+s", "i", "e")
	g.shut.Store(true)
	m, ch := begin(t, m, g, "y")
	m, _ = pk(t, m, "esc")
	m = finish(t, m, ch)
	if generationOf(t, db, keySet(s)) != 1 || !strings.Contains(m.status, "refresh cancelled") {
		t.Errorf("generation %d status %q", generationOf(t, db, keySet(s)), m.status)
	}
}

func TestEscWhileCheckingForNewerIndexesRefreshesNothing(t *testing.T) {
	s := newPubSite(t, nil, false)
	s.publishAt(t, pubDocs(s.URL), 1)
	g := holdAt(s.Server, func(p string) bool { return strings.HasSuffix(p, "manifest.json") })
	g.shut.Store(false)
	m, db := libraryAt(t, s)
	store(t, db, s, "mirror")
	g.shut.Store(true)
	m, _ = pk(t, m, "alt+s", "i")
	m, ch := begin(t, m, g, "e")
	m, _ = pk(t, m, "esc")
	m = finish(t, m, ch)
	if m.busy || !strings.Contains(m.status, "refresh cancelled") {
		t.Errorf("busy %v status %q", m.busy, m.status)
	}
}

func TestEscStopsABuildAndWritesNothing(t *testing.T) {
	srv, _ := tocUISite(t)
	var pages atomic.Int32
	g := holdAt(srv, func(p string) bool { return strings.HasSuffix(p, ".md") && pages.Add(1) > 3 })
	g.shut.Store(false)
	m := openTOC(t, srv, "/p/b.md")
	db := filepath.Join(t.TempDir(), "corpus.db")
	m = withCorpus(m, db)
	var said []string
	var at Model
	m = m.WithNotify(func(msg tea.Msg) {
		next, _ := at.Update(msg)
		said = append(said, next.(Model).status)
	})
	at = m
	g.shut.Store(true)
	m, ch := begin(t, m, g, "F")
	m, _ = pk(t, m, "esc")
	m = finish(t, m, ch)
	if m.filling || !strings.Contains(m.status, "build cancelled") {
		t.Errorf("filling %v status %q", m.filling, m.status)
	}
	if got := setsOf(t, db); len(got) != 0 {
		t.Errorf("sets %v", got)
	}
	if !strings.Contains(strings.Join(said, "\n"), "pages") {
		t.Errorf("no page count was said: %q", said)
	}
}

func TestEscCancelsASearchOfASitesIndexAndTheNextOneWorks(t *testing.T) {
	s := newPubSiteIndexed(t, nil, false)
	g := holdAt(s.Server, onFiles)
	g.shut.Store(false)
	m := atPub(t, s)
	m, _ = pk(t, m, "S", "esc", "S")
	for i := 0; i < 6 && target(m) != "site"; i++ {
		m, _ = pk(t, m, "tab")
	}
	m = typeText(t, m, "river")
	g.shut.Store(true)
	m, ch := begin(t, m, g, "enter")
	m, _ = pk(t, m, "esc")
	m = finish(t, m, ch)
	if m.busy || !strings.Contains(m.status, "cancelled") {
		t.Errorf("busy %v status %q", m.busy, m.status)
	}
	g.shut.Store(false)
	m = findOnSite(t, m, "river")
	if !isCorpusAddr(m.view.Page.URL) {
		t.Errorf("the next search shows %s, status %q", m.view.Page.URL, m.status)
	}
}
