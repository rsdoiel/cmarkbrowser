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

	tea "charm.land/bubbletea/v2"
	"github.com/rsdoiel/cmarkbrowser/internal/render"
	"github.com/rsdoiel/markdownweb/fetch"
	"github.com/rsdoiel/markdownweb/page"
)

func tea_size() tea.Msg { return tea.WindowSizeMsg{Width: 200, Height: 24} }

// searchSite serves Markdown pages, and a Link header naming a search service
// on the pages listed in offers (path to header value). It counts requests.
type searchSite struct {
	*httptest.Server
	mu    sync.Mutex
	paths map[string]int
}

func (s *searchSite) hits(p string) int { s.mu.Lock(); defer s.mu.Unlock(); return s.paths[p] }
func (s *searchSite) total() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, c := range s.paths {
		n += c
	}
	return n
}

func newSearchSite(t *testing.T, offers map[string]string) *searchSite {
	t.Helper()
	s := &searchSite{paths: map[string]int{}}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.paths[r.URL.Path]++
		s.mu.Unlock()
		if v, ok := offers[r.URL.Path]; ok {
			w.Header().Set("Link", v)
		}
		w.Header().Set("Content-Type", "text/markdown")
		switch r.URL.Path {
		case "/a.md":
			fmt.Fprint(w, "# Alpha\n\n[plain](plain.md) and [other](other.md)\n")
		case "/plain.md", "/other.md":
			fmt.Fprint(w, "# Plain\n")
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(s.Close)
	return s
}

func openAt(t *testing.T, addr string) Model {
	t.Helper()
	m := New(addr, render.Glamour{Style: "notty"})
	m = drive(t, m, m.Init())
	next, _ := m.Update(tea_size())
	return next.(Model)
}

const descLink = `</opensearch.xml>; rel="search"; type="application/opensearchdescription+xml"; title="Wren"`

func footer(m Model) string {
	lines := strings.Split(strings.TrimRight(m.View().Content, "\n"), "\n")
	return lines[len(lines)-1]
}

// cmarkbrowser DR-0005 items 1 and 2: a page served with the Link header offers
// a service, and the footer says so with no request.
func TestAPageWithTheLinkHeaderOffersAServiceAndTheFooterSaysSo(t *testing.T) {
	s := newSearchSite(t, map[string]string{"/a.md": descLink})
	m := openAt(t, s.URL+"/a.md")
	if len(m.services) != 1 {
		t.Fatalf("services: %#v", m.services)
	}
	sv := m.services[0]
	if sv.Title != "Wren" || sv.Description != s.URL+"/opensearch.xml" || sv.CrossOrigin {
		t.Errorf("service: %#v", sv)
	}
	if f := footer(m); !strings.Contains(f, "S search Wren") || strings.Contains(f, "S find") {
		t.Errorf("footer: %q", f)
	}
	if s.total() != 1 || s.hits("/a.md") != 1 {
		t.Errorf("the page cost %d requests (%v); the hint must cost none", s.total(), s.paths)
	}
}

func TestTheHintKeepsFillWhenThereIsACorpus(t *testing.T) {
	s := newSearchSite(t, map[string]string{"/a.md": descLink})
	m := New(s.URL+"/a.md", render.Glamour{Style: "notty"})
	m = withCorpus(m, corpusFile(t))
	m = drive(t, m, m.Init())
	next, _ := m.Update(tea_size())
	f := footer(next.(Model))
	if !strings.Contains(f, "S search Wren") || !strings.Contains(f, "F fill") {
		t.Errorf("footer: %q", f)
	}
}

func TestWithoutATitleTheHintNamesTheHost(t *testing.T) {
	s := newSearchSite(t, map[string]string{"/a.md": `</opensearch.xml>; rel="search"; type="application/opensearchdescription+xml"`})
	m := openAt(t, s.URL+"/a.md")
	host := strings.TrimPrefix(s.URL, "http://")
	if f := footer(m); !strings.Contains(f, "S search "+host) {
		t.Errorf("footer: %q", f)
	}
}

func TestAPageWithoutTheHeaderOffersNoServiceAndTheFooterIsAsBefore(t *testing.T) {
	s := newSearchSite(t, nil)
	m := openAt(t, s.URL+"/a.md")
	if len(m.services) != 0 {
		t.Errorf("services: %#v", m.services)
	}
	if f := footer(m); strings.Contains(f, "S search") || strings.Contains(f, "S find") {
		t.Errorf("footer: %q", f)
	}
	m2 := New(s.URL+"/a.md", render.Glamour{Style: "notty"})
	m2 = withCorpus(m2, corpusFile(t))
	m2 = drive(t, m2, m2.Init())
	next, _ := m2.Update(tea_size())
	if f := footer(next.(Model)); !strings.Contains(f, "S find  F fill") {
		t.Errorf("with a corpus the footer is DR-0003's: %q", f)
	}
}

func TestOtherLinksAndOtherTypesAreNotServices(t *testing.T) {
	s := newSearchSite(t, map[string]string{"/a.md": `</n>; rel="next", </h>; rel="search"; type="text/html", </o.xml>; type="application/opensearchdescription+xml"`})
	m := openAt(t, s.URL+"/a.md")
	if len(m.services) != 0 {
		t.Errorf("services: %#v", m.services)
	}
}

func TestTheHintGoesWhenTheReaderLeavesAndComesBackWithThePage(t *testing.T) {
	s := newSearchSite(t, map[string]string{"/a.md": descLink})
	m := openAt(t, s.URL+"/a.md")
	m = press(t, m, "1", "enter") // plain.md has no header
	if len(m.services) != 0 || strings.Contains(footer(m), "S search") {
		t.Errorf("hint stayed: %#v / %q", m.services, footer(m))
	}
	m = press(t, m, "b")
	if len(m.services) != 1 || !strings.Contains(footer(m), "S search Wren") {
		t.Errorf("hint did not come back: %#v / %q", m.services, footer(m))
	}
}

func TestAServiceOnAnotherOriginIsKnownAndNamedWithItsHost(t *testing.T) {
	s := newSearchSite(t, map[string]string{"/a.md": `<http://search.example/opensearch.xml>; rel="search"; type="application/opensearchdescription+xml"; title="Provider"`})
	m := openAt(t, s.URL+"/a.md")
	if len(m.services) != 1 || !m.services[0].CrossOrigin {
		t.Fatalf("services: %#v", m.services)
	}
	if f := footer(m); !strings.Contains(f, "S search Provider (search.example)") {
		t.Errorf("footer: %q", f)
	}
}

func TestTheFirstOfSeveralServicesIsTheOneShown(t *testing.T) {
	s := newSearchSite(t, map[string]string{"/a.md": descLink + `, </two.xml>; rel="search"; type="application/opensearchdescription+xml"; title="Second"`})
	m := openAt(t, s.URL+"/a.md")
	if len(m.services) != 2 || !strings.Contains(footer(m), "S search Wren") || strings.Contains(footer(m), "Second") {
		t.Errorf("%#v / %q", m.services, footer(m))
	}
}

func TestAHostileTitleIsShownAsTextNeverAsControlOrMarkup(t *testing.T) {
	// U+0085 is a C1 control; the header carries it as UTF-8
	s := newSearchSite(t, map[string]string{"/a.md": "</opensearch.xml>; rel=\"search\"; type=\"application/opensearchdescription+xml\"; title=\"re\u0085d<b>x</b>\u009b[31m\""})
	m := openAt(t, s.URL+"/a.md")
	f := footer(m)
	for _, r := range f {
		if r < 0x20 && r != '\t' || (r >= 0x7f && r <= 0x9f) {
			t.Fatalf("control character %U in the footer %q", r, f)
		}
	}
	if !strings.Contains(f, "S search re") {
		t.Errorf("footer: %q", f)
	}
}

func TestAHostileHeaderIsBounded(t *testing.T) {
	var parts []string
	for i := 0; i < 1000; i++ {
		parts = append(parts, fmt.Sprintf(`</s%d.xml>; rel="search"; type="application/opensearchdescription+xml"; title="T%d"`, i, i))
	}
	s := newSearchSite(t, map[string]string{"/a.md": strings.Join(parts, ", ")})
	m := openAt(t, s.URL+"/a.md")
	if len(m.services) == 0 || len(m.services) > 16 {
		t.Errorf("%d services", len(m.services))
	}
}

func TestAFileAPageOfTheCorpusAndAHeaderlessResponseOfferNothing(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.md")
	if err := os.WriteFile(f, []byte("# local\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	m := New(f, render.Glamour{Style: "notty"}).WithLocalStart()
	m = drive(t, m, m.Init())
	if len(m.services) != 0 {
		t.Errorf("a local file offered %#v", m.services)
	}
	// even a page that somehow carries links offers nothing unless it came from the web
	links := []fetch.Link{{Target: "http://h.example/o.xml", Rel: []string{"search"}, Type: "application/opensearchdescription+xml"}}
	for _, addr := range []string{corpusScheme + "x", "file:///tmp/a.md", "ftp://h.example/a.md", "bookmarks.md", ""} {
		if got := servicesOf(&page.Page{URL: addr, Links: links}); got != nil {
			t.Errorf("%q offered %#v", addr, got)
		}
	}
}
