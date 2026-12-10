package ui

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/rsdoiel/cmarkbrowser/internal/render"
)

// A published index is read at a site's pace (cmarkfind DR-0026) and each search
// is a run of its own (cmarkfind DR-0029).

// TestMain takes the waits between requests out of the tests, and keeps every
// test away from the real configuration directory.
func TestMain(m *testing.M) {
	indexSleep = func(time.Duration) {}
	dir, err := os.MkdirTemp("", "cmarkbrowser-config")
	if err != nil {
		panic(err)
	}
	os.Setenv("XDG_CONFIG_HOME", dir)
	os.Setenv("HOME", dir)
	os.Setenv("XDG_DATA_HOME", filepath.Join(dir, "data"))
	os.Unsetenv("CMARKBROWSER_DIR")
	os.Unsetenv("CMARKFIND_DIR")
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// waits records the pauses asked for from here on; set it before the model is made.
func waits(t *testing.T) func() []time.Duration {
	t.Helper()
	var mu sync.Mutex
	var got []time.Duration
	held := indexSleep
	indexSleep = func(d time.Duration) { mu.Lock(); got = append(got, d); mu.Unlock() }
	t.Cleanup(func() { indexSleep = held })
	return func() []time.Duration { mu.Lock(); defer mu.Unlock(); return append([]time.Duration(nil), got...) }
}

// intercept answers a request for a path holding part with status while on, and
// notes the User-Agent of every request under /cmarkfind/.
type intercept struct {
	mu     sync.Mutex
	part   string
	status int
	agents map[string]bool
}

func interceptAt(s *pubSite) *intercept {
	c := &intercept{agents: map[string]bool{}}
	next := s.Config.Handler
	s.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.mu.Lock()
		if strings.HasPrefix(r.URL.Path, "/cmarkfind/") {
			c.agents[r.UserAgent()] = true
		}
		status := 0
		if c.status != 0 && strings.Contains(r.URL.Path, c.part) {
			status = c.status
		}
		c.mu.Unlock()
		if status != 0 {
			s.mu.Lock()
			s.paths[r.URL.Path]++
			s.mu.Unlock()
			w.WriteHeader(status)
			return
		}
		next.ServeHTTP(w, r)
	})
	return c
}

func (c *intercept) answer(part string, status int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.part, c.status = part, status
}

func findOnSite(t *testing.T, m Model, q string) Model {
	t.Helper()
	m, _ = pk(t, m, "S", "esc", "S")
	for i := 0; i < 6 && target(m) != "site"; i++ {
		m, _ = pk(t, m, "tab")
	}
	m = typeText(t, m, q)
	m, _ = pk(t, m, "enter")
	return m
}

func noFileTwice(t *testing.T, s *pubSite) {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	for p, n := range s.paths {
		if strings.Contains(p, ".cbor") && n > 1 {
			t.Errorf("%s was fetched %d times", p, n)
		}
	}
}

func TestALaterSearchOfASitesIndexFetchesWhatItLacksAndNothingTwice(t *testing.T) {
	s := newPubSiteIndexed(t, nil, false)
	m := atPub(t, s)
	m = findOnSite(t, m, "river")
	first := s.under("/cmarkfind/")
	m = findOnSite(t, m, "fox")
	if out := plain(m.View().Content); !strings.Contains(out, "Foxes") {
		t.Fatalf("the second search found no fox (status %q):\n%s", m.status, out)
	}
	if s.under("/cmarkfind/") <= first {
		t.Error("the second search needed no new file, so it proves nothing")
	}
	noFileTwice(t, s)
	if s.hits("/cmarkfind/manifest.json") > 2 { // the probe, and the opening
		t.Errorf("the manifest was asked for %d times", s.hits("/cmarkfind/manifest.json"))
	}
}

func TestASitesIndexIsReadAtThePaceAfterRobotsUnderOurName(t *testing.T) {
	slept := waits(t)
	s := newPubSiteIndexed(t, nil, false)
	c := interceptAt(s)
	m := atPub(t, s)
	m = findOnSite(t, m, "river")
	files := s.under("/cmarkfind/")
	if n := len(slept()); n < files-1 || files < 3 {
		t.Errorf("%d index requests and %d waits", files, n)
	}
	if s.hits("/robots.txt") == 0 {
		t.Error("robots.txt was not read")
	}
	for a := range c.agents {
		if !strings.HasPrefix(a, "cmarkbrowser/") {
			t.Errorf("User-Agent %q", a)
		}
	}
}

func TestA429StopsOneSearchOfASitesIndexAndNotTheNext(t *testing.T) {
	s := newPubSiteIndexed(t, nil, false)
	c := interceptAt(s)
	m := atPub(t, s)
	m = findOnSite(t, m, "river")
	c.answer(".cbor", http.StatusTooManyRequests)
	before := s.under("/cmarkfind/")
	m = findOnSite(t, m, "fox")
	if !strings.Contains(m.status, "429") {
		t.Errorf("status %q", m.status)
	}
	if n := s.under("/cmarkfind/") - before; n != 1 {
		t.Errorf("%d requests after a 429", n)
	}
	c.answer("", 0)
	m = findOnSite(t, m, "fox")
	if !strings.Contains(plain(m.View().Content), "Foxes") {
		t.Errorf("the next search did not ask again (status %q)", m.status)
	}
}

func TestALibrarySearchOfAReferenceKeepsThePaceUnderOurName(t *testing.T) {
	s := newPubSiteIndexed(t, nil, false)
	c := interceptAt(s)
	_, db := withLibrary(t, s)
	store(t, db, s, "reference")
	c.mu.Lock()
	c.agents = map[string]bool{}
	c.mu.Unlock()
	slept := waits(t)
	m := withCorpus(New(s.URL+"/a.md", render.Glamour{Style: "notty"}), db)
	m = narrow(drive(t, m, m.Init()), 100, 30)
	before := s.under("/cmarkfind/")
	m = findOnSite(t, m, "river")
	if !strings.Contains(plain(m.View().Content), "River notes") {
		t.Fatalf("no results (status %q):\n%s", m.status, plain(m.View().Content))
	}
	files := s.under("/cmarkfind/") - before
	if n := len(slept()); files < 3 || n < files-1 {
		t.Errorf("%d index requests and %d waits", files, n)
	}
	for a := range c.agents {
		if !strings.HasPrefix(a, "cmarkbrowser/") {
			t.Errorf("User-Agent %q", a)
		}
	}
}

func TestADownloadIsMadeAtThePace(t *testing.T) {
	slept := waits(t)
	s := newPubSiteIndexed(t, nil, false)
	m, db := libraryAt(t, s)
	m = openSub(t, m)
	m, _ = pk(t, m, "d", "y")
	if setsOf(t, db)[keySet(s)] != "mirror" {
		t.Fatalf("not downloaded: %q", m.status)
	}
	if n, files := len(slept()), onDiskFiles(s.indexDir); n < files {
		t.Errorf("%d files and %d waits", files, n)
	}
}

func TestAReplaceThatFailsPartwayKeepsTheIndexSet(t *testing.T) {
	s := newPubSite(t, nil, false)
	s.publishAt(t, pubDocs(s.URL), 1)
	c := interceptAt(s)
	m, db := libraryAt(t, s)
	store(t, db, s, "mirror")
	s.publishAt(t, append(pubDocs(s.URL), indexDoc(s.URL+"/new.md", "New page", "a brand new river page")), 4)
	c.answer(".cbor", http.StatusInternalServerError)
	m, _ = pk(t, m, "alt+s", "i", "p", "y")
	if got := setsOf(t, db)[keySet(s)]; got != "mirror" {
		t.Fatalf("the index set was lost: %q (status %q)", got, m.status)
	}
	if g := generationOf(t, db, keySet(s)); g != 1 || !strings.HasPrefix(m.status, "not replaced") {
		t.Errorf("generation %d, status %q", g, m.status)
	}
}
