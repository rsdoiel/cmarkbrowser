package ui

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/rsdoiel/cmarkbrowser/internal/render"
	"github.com/rsdoiel/cmarkfind/corpus"
	"github.com/rsdoiel/cmarkfind/server"
	"github.com/rsdoiel/markdownweb/fetch"
	"github.com/rsdoiel/markdownweb/page"
	"github.com/rsdoiel/markdownweb/toc"

	tea "charm.land/bubbletea/v2"
)

// The tests of cmarkbrowser DR-0007 (T2 of plans/20261128-search-targets-plan.md):
// S swaps the footer for a prompt with targets, Tab cycles them, Enter runs the
// query on the active one and Esc abandons it. T2 builds Page, Library (the
// corpus search of DR-0003) and Service; Site comes with the probe in T3.
//
// Seams: Model.searchTarget (the open prompt's target: "page", "site", "library",
// "service", "" for none) and the footer text of each prompt.

func target(m Model) string { return m.searchTarget() }

// ---- a real cmarkfind server ----

func realService(t *testing.T) string {
	t.Helper()
	t.Setenv("CMARKFIND_INDEX", "")
	db, err := corpus.Open(filepath.Join(t.TempDir(), "service.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	root := t.TempDir()
	var lines strings.Builder
	for i := 0; i < 120; i++ {
		name := fmt.Sprintf("p%03d.md", i)
		os.WriteFile(filepath.Join(root, name), []byte(fmt.Sprintf("# Page %d\n\ntomatoes grow on page %d\n", i, i)), 0o644)
		fmt.Fprintf(&lines, `<outline text="%s" url="https://svc.example/%s"/>`, name, name)
	}
	os.MkdirAll(filepath.Join(root, ".well-known"), 0o755)
	os.WriteFile(filepath.Join(root, ".well-known", "toc.opml"), []byte(`<opml version="2.0"><head/><body>`+lines.String()+`</body></opml>`), 0o644)
	ctx := context.Background()
	if _, err := db.FillLocal(ctx, root, toc.Limits{}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.BuildSets(ctx, "", 0); err != nil {
		t.Fatal(err)
	}
	srv := server.New(db, server.Settings{Concurrency: 4, Results: 50, Info: true, Title: "Tomatoes"}, server.Version{Name: "cmarkfind", Version: "0.0.0"})
	ln, err := server.Listen(0)
	if err != nil {
		t.Fatal(err)
	}
	cctx, cancel := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() { done <- srv.Serve(cctx, ln) }()
	t.Cleanup(func() {
		cancel()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
		}
	})
	return fmt.Sprintf("http://127.0.0.1:%d", ln.Addr().(*net.TCPAddr).Port)
}

// ---- a counting stand-in service ----

type svc struct {
	*httptest.Server
	mu      sync.Mutex
	paths   map[string]int
	queries []string
	// behaviour
	desc        string // the description body; "" means a good one for this server
	descType    string
	searchCode  int    // 0 means 200
	noMarkdown  bool   // the description offers no text/markdown Url
	otherOrigin string // when set, the templates point there
	title       string
}

func (s *svc) hits(p string) int { s.mu.Lock(); defer s.mu.Unlock(); return s.paths[p] }
func (s *svc) total() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, c := range s.paths {
		n += c
	}
	return n
}
func (s *svc) lastQuery() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.queries) == 0 {
		return ""
	}
	return s.queries[len(s.queries)-1]
}

func newSvc(t *testing.T, tune ...func(*svc)) *svc {
	t.Helper()
	s := &svc{paths: map[string]int{}, title: "Counting"}
	for _, f := range tune {
		f(s)
	}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.paths[r.URL.Path]++
		if r.URL.Path == "/search" {
			s.queries = append(s.queries, r.URL.Query().Get("q"))
		}
		s.mu.Unlock()
		w.Header().Set("Link", `</opensearch.xml>; rel="search"; type="application/opensearchdescription+xml"; title="`+s.title+`"`)
		switch r.URL.Path {
		case "/opensearch.xml":
			ct := s.descType
			if ct == "" {
				ct = "application/opensearchdescription+xml"
			}
			w.Header().Set("Content-Type", ct)
			if s.desc != "" {
				w.Write([]byte(s.desc))
				return
			}
			base := "http://" + r.Host
			if s.otherOrigin != "" {
				base = s.otherOrigin
			}
			md := `<Url type="text/markdown" template="` + base + `/search?q={searchTerms}&amp;count={count?}&amp;startIndex={startIndex?}"/>`
			if s.noMarkdown {
				md = `<Url type="application/json" template="` + base + `/search.json?q={searchTerms}"/>`
			}
			fmt.Fprintf(w, `<?xml version="1.0"?><OpenSearchDescription xmlns="http://a9.com/-/spec/opensearch/1.1/"><ShortName>Counting</ShortName><Description>d</Description>%s</OpenSearchDescription>`, md)
		case "/search":
			if s.searchCode != 0 {
				w.WriteHeader(s.searchCode)
				fmt.Fprint(w, "no")
				return
			}
			w.Header().Set("Content-Type", "text/markdown")
			fmt.Fprintf(w, "# Results\n\nHits 1 to 1 of 1\n\n- [A hit](http://%s/hit.md)\n\n[Next](?q=%s&startIndex=2)\n", r.Host, url.QueryEscape(r.URL.Query().Get("q")))
		default:
			w.Header().Set("Content-Type", "text/markdown")
			fmt.Fprint(w, "# Home\n\n[other](other.md)\n")
		}
	}))
	t.Cleanup(s.Close)
	return s
}

func atSvc(t *testing.T, s *svc) Model {
	t.Helper()
	m := New(s.URL+"/", render.Glamour{Style: "notty"})
	m = drive(t, m, m.Init())
	return narrow(m, 100, 30)
}

// withBoth is a model on the service's home page that also has a corpus with pages in it.
func withBoth(t *testing.T, s *svc) Model {
	t.Helper()
	m, db := fillAll(t)
	m = narrow(m, 100, 30)
	m = m.WithCorpus(db, "test")
	m.fillPause = 0
	next := m.load(s.URL+"/", -1, "start")
	return drive(t, m, next)
}

// ---- the prompt ----

func TestSSwapsTheFooterForAPagePromptWhenThereIsNothingElseToSearch(t *testing.T) {
	m := midHistory(t) // no corpus, no service
	m, _ = pk(t, m, "S")
	if target(m) != "page" {
		t.Fatalf("target %q", target(m))
	}
	if f := footerOf(m); !strings.HasPrefix(f, "search page: ") {
		t.Errorf("footer %q", f)
	}
	m, _ = pk(t, m, "h", "o", "m", "e")
	if f := footerOf(m); !strings.HasPrefix(f, "search page: home") {
		t.Errorf("the typed text is not in the footer: %q", f)
	}
	m, _ = pk(t, m, "enter")
	if target(m) != "" || len(m.matches) == 0 {
		t.Errorf("Enter should run the page search: target %q, matches %d", target(m), len(m.matches))
	}
}

func TestEscAbandonsTheSearchAndTheFooterReturns(t *testing.T) {
	m := narrow(midHistory(t), 100, 30)
	before := snap(m)
	m, _ = pk(t, m, "S", "x", "y", "esc")
	if target(m) != "" || len(m.matches) != 0 {
		t.Errorf("target %q matches %d", target(m), len(m.matches))
	}
	if f := footerOf(m); !strings.HasPrefix(f, footBase) {
		t.Errorf("the footer did not return: %q", f)
	}
	after := snap(m)
	if after != before {
		t.Errorf("Esc changed the page: %+v then %+v", before, after)
	}
}

func TestSlashOpensThePagePromptWhateverElseIsAvailable(t *testing.T) {
	s := newSvc(t)
	m := withBoth(t, s)
	m, _ = pk(t, m, "/")
	if target(m) != "page" {
		t.Errorf("/ opened %q", target(m))
	}
}

func TestAnEmptyQueryDoesNothingOnAnyTarget(t *testing.T) {
	s := newSvc(t)
	m := withBoth(t, s)
	for i := 0; i < 3; i++ {
		before := snap(m)
		m, _ = pk(t, m, "S", "enter")
		after := snap(m)
		after.status, before.status = "", ""
		if after != before || target(m) != "" {
			t.Fatalf("an empty query did something: %+v then %+v", before, after)
		}
		m, _ = pk(t, m, "S", "tab", "enter") // the next target, empty
	}
	if s.hits("/search") != 0 || s.hits("/opensearch.xml") != 0 { // an empty query sent nothing to the service
		t.Errorf("the service was asked: %v", s.paths)
	}
}

// ---- which target opens first, and the cycle ----

func TestTheFirstTargetIsLibraryWhenThereIsACorpusNeverService(t *testing.T) {
	s := newSvc(t)
	m := withBoth(t, s)
	m, _ = pk(t, m, "S")
	if target(m) != "library" {
		t.Errorf("with a corpus and a service the first target is %q", target(m))
	}
	if f := footerOf(m); !strings.HasPrefix(f, "search all index sets") {
		t.Errorf("footer %q", f)
	}
}

func TestTheFirstTargetIsPageWhenOnlyAServiceIsOffered(t *testing.T) {
	m := atSvc(t, newSvc(t))
	if len(m.services) != 1 {
		t.Fatal("the page does not offer the service")
	}
	m, _ = pk(t, m, "S")
	if target(m) != "page" {
		t.Errorf("the first target is %q: a service is never the first", target(m))
	}
}

func TestTabAndShiftTabCycleTheAvailableTargetsAndKeepTheText(t *testing.T) {
	m := withBoth(t, newSvc(t))
	m, _ = pk(t, m, "S", "o", "t")
	seq := []string{target(m)}
	for i := 0; i < 3; i++ {
		m, _ = pk(t, m, "tab")
		seq = append(seq, target(m))
	}
	want := []string{"library", "service", "page", "library"}
	if strings.Join(seq, ",") != strings.Join(want, ",") {
		t.Errorf("Tab went %v, want %v", seq, want)
	}
	if !strings.Contains(footerOf(m), "ot") {
		t.Errorf("the typed text was lost: %q", footerOf(m))
	}
	m, _ = pk(t, m, "shift+tab")
	if target(m) != "page" {
		t.Errorf("Shift+Tab from library went to %q", target(m))
	}
	m, _ = pk(t, m, "shift+tab")
	if target(m) != "service" {
		t.Errorf("Shift+Tab wraps to %q", target(m))
	}
}

func TestTabSkipsTargetsThatAreNotAvailable(t *testing.T) {
	m := midHistory(t) // only Page
	m, _ = pk(t, m, "S", "tab", "tab", "shift+tab")
	if target(m) != "page" {
		t.Errorf("with one target Tab moved to %q", target(m))
	}
	m = atSvc(t, newSvc(t)) // Page and Service
	m, _ = pk(t, m, "S", "tab")
	if target(m) != "service" {
		t.Errorf("Tab went to %q", target(m))
	}
	m, _ = pk(t, m, "tab")
	if target(m) != "page" {
		t.Errorf("Tab went to %q", target(m))
	}
}

func TestTheLastTargetUsedOpensNextTime(t *testing.T) {
	s := newSvc(t)
	m := withBoth(t, s)
	m, _ = pk(t, m, "S", "tab", "t", "o", "m", "enter") // library -> service
	if target(m) != "" {
		t.Fatalf("still prompting: %q", target(m))
	}
	m, _ = pk(t, m, "S")
	if target(m) != "service" {
		t.Errorf("after a service search the next S opens on %q", target(m))
	}
	m, _ = pk(t, m, "tab") // service -> page
	m, _ = pk(t, m, "x", "enter")
	m, _ = pk(t, m, "S")
	if target(m) != "page" {
		t.Errorf("after a page search the next S opens on %q", target(m))
	}
}

func TestTheServicePromptNamesTheServiceAndWhereTheQueryGoes(t *testing.T) {
	s := newSvc(t)
	m := atSvc(t, s)
	m, _ = pk(t, m, "S", "tab")
	f := footerOf(m)
	host := strings.TrimPrefix(s.URL, "http://")
	if !strings.HasPrefix(f, "search service (Counting, "+host+"): ") {
		t.Errorf("footer %q", f)
	}
}

func TestTheCorpusSearchOfDR0003IsTheLibraryTarget(t *testing.T) {
	m, _ := fillAll(t)
	m, _ = pk(t, m, "S")
	// the corpus holds this site's set, so Site is available and comes first (DR-0007 item 3)
	for i := 0; i < 4 && target(m) != "library"; i++ {
		m, _ = pk(t, m, "tab")
	}
	if target(m) != "library" {
		t.Fatalf("target %q", target(m))
	}
	m = typeText(t, m, "post")
	m, _ = pk(t, m, "enter")
	if out := m.View().Content; !strings.Contains(out, "3 hits") {
		t.Errorf("the corpus results are not shown:\n%s", out)
	}
}

func TestACorpusThatIsMissingIsNotATargetAndSOpensOnPage(t *testing.T) {
	srv, _ := tocUISite(t)
	missing := filepath.Join(t.TempDir(), "none.db")
	m := withCorpus(openTOC(t, srv, "/p/b.md"), missing)
	m, _ = pk(t, m, "S")
	if target(m) != "page" {
		t.Errorf("target %q", target(m))
	}
	if _, err := os.Stat(missing); err == nil {
		t.Error("a search created the corpus")
	}
}

// ---- searching a service ----

func TestSearchingTheServiceLoadsItsMarkdownResultsAsAPageInHistory(t *testing.T) {
	base := realService(t)
	m := New(base+"/", render.Glamour{Style: "notty"})
	m = drive(t, m, m.Init())
	m = narrow(m, 100, 40)
	if len(m.services) != 1 {
		t.Fatalf("the real server's page offers %d services", len(m.services))
	}
	hist := len(m.hist)
	m, _ = pk(t, m, "S", "tab")
	if target(m) != "service" {
		t.Fatalf("target %q", target(m))
	}
	m, _ = pk(t, m, "t", "o", "m", "a", "t", "o", "e", "s", "enter")
	out := plain(m.View().Content)
	if !strings.Contains(m.view.Page.URL, "/search?q=tomatoes") {
		t.Fatalf("the results page is at %q", m.view.Page.URL)
	}
	if !strings.Contains(out, "Hits 1 to") || !strings.Contains(out, "of 120") {
		t.Errorf("the results are not the service's:\n%s", out)
	}
	if len(m.hist) != hist+1 {
		t.Errorf("history %d, want %d: the results have an address and are in history", len(m.hist), hist+1)
	}
	if len(m.view.Links) < 3 {
		t.Errorf("results should have numbered links, got %d", len(m.view.Links))
	}
	if len(m.services) != 1 {
		t.Error("the results page does not offer the service again")
	}
	// back is the page the search was made from, and forward the results again
	m, _ = pk(t, m, "b")
	if m.view.Page.URL != base+"/" {
		t.Errorf("back went to %q", m.view.Page.URL)
	}
	m, _ = pk(t, m, "f")
	if !strings.Contains(m.view.Page.URL, "/search?q=tomatoes") {
		t.Errorf("forward went to %q", m.view.Page.URL)
	}
}

func TestPagingAndFacetLinksOfTheResultsStayAtTheService(t *testing.T) {
	base := realService(t)
	m := New(base+"/search?q=tomatoes", render.Glamour{Style: "notty"})
	m = drive(t, m, m.Init())
	m = narrow(m, 100, 60)
	next := 0
	for _, l := range m.view.Links {
		if strings.Contains(l.URL, "startIndex=51") {
			next = l.N
		}
	}
	if next == 0 {
		t.Fatalf("no Next link among %d links", len(m.view.Links))
	}
	for _, d := range fmt.Sprint(next) {
		m, _ = pk(t, m, string(d))
	}
	m, _ = pk(t, m, "enter")
	if !strings.HasPrefix(m.view.Page.URL, base+"/search") || !strings.Contains(m.view.Page.URL, "startIndex=51") {
		t.Errorf("Next went to %q", m.view.Page.URL)
	}
	if !strings.Contains(plain(m.View().Content), "Hits 51 to") {
		t.Errorf("the second page is not shown:\n%s", plain(m.View().Content))
	}
}

func TestTheQueryIsSentOnceToThePagesOriginAndEncoded(t *testing.T) {
	s := newSvc(t)
	m := atSvc(t, s)
	m, _ = pk(t, m, "S", "tab")
	m = typeText(t, m, "a b&c#d=é")
	m, _ = pk(t, m, "enter")
	if got := s.lastQuery(); got != "a b&c#d=é" {
		t.Errorf("the service received %q", got)
	}
	if s.hits("/search") != 1 {
		t.Errorf("/search was asked %d times", s.hits("/search"))
	}
	long := strings.Repeat("ab ", 300)
	m, _ = pk(t, m, "S")
	m = typeText(t, m, long)
	m, _ = pk(t, m, "enter")
	if got := s.lastQuery(); got != strings.TrimSpace(long) {
		t.Errorf("a long query came back as %d bytes", len(got))
	}
}

func TestTheDescriptionIsFetchedWhenAQueryIsEnteredAndOncePerAddress(t *testing.T) {
	s := newSvc(t)
	m := atSvc(t, s)
	if s.hits("/opensearch.xml") != 0 {
		t.Fatal("the description was fetched when the page loaded")
	}
	m, _ = pk(t, m, "S", "tab")
	if s.hits("/opensearch.xml") != 0 {
		t.Fatal("the description was fetched when the prompt opened")
	}
	m = typeText(t, m, "one")
	m, _ = pk(t, m, "enter")
	if s.hits("/opensearch.xml") != 1 {
		t.Fatalf("the description was fetched %d times", s.hits("/opensearch.xml"))
	}
	m, _ = pk(t, m, "S")
	m = typeText(t, m, "two")
	m, _ = pk(t, m, "enter")
	if s.hits("/opensearch.xml") != 1 || s.hits("/search") != 2 {
		t.Errorf("a second search: description %d, search %d", s.hits("/opensearch.xml"), s.hits("/search"))
	}
}

func TestAFailedDescriptionIsTriedAgainAtTheNextSearch(t *testing.T) {
	s := newSvc(t, func(s *svc) { s.descType = "text/html" })
	m := atSvc(t, s)
	m, _ = pk(t, m, "S", "tab", "x", "enter")
	if s.hits("/opensearch.xml") != 1 || s.hits("/search") != 0 {
		t.Fatalf("description %d, search %d", s.hits("/opensearch.xml"), s.hits("/search"))
	}
	m, _ = pk(t, m, "S", "y", "enter")
	if s.hits("/opensearch.xml") != 2 {
		t.Errorf("a failed fetch was not tried again: %d", s.hits("/opensearch.xml"))
	}
}

func TestAServiceThatFailsIsAStatusLineAndNoPage(t *testing.T) {
	cases := map[string]func(*svc){
		"a 400":              func(s *svc) { s.searchCode = 400 },
		"a 503":              func(s *svc) { s.searchCode = 503 },
		"no Markdown search": func(s *svc) { s.noMarkdown = true },
		"not a description":  func(s *svc) { s.descType = "text/html" },
		"an oversize description": func(s *svc) {
			s.desc = `<?xml version="1.0"?><OpenSearchDescription xmlns="http://a9.com/-/spec/opensearch/1.1/"><ShortName>x</ShortName><Description>d</Description><LongName>` + strings.Repeat("a", 70<<10) + `</LongName></OpenSearchDescription>`
		},
		"a bad document": func(s *svc) { s.desc = "# not xml" },
	}
	for name, tune := range cases {
		t.Run(name, func(t *testing.T) {
			s := newSvc(t, tune)
			m := atSvc(t, s)
			before := snap(m)
			m, _ = pk(t, m, "S", "tab", "q", "enter")
			if m.status == "" {
				t.Error("no status line")
			}
			after := snap(m)
			after.status, before.status, after.busy, before.busy = "", "", false, false
			if after != before {
				t.Errorf("the page changed: %+v then %+v", before, after)
			}
			if name == "no Markdown search" && !strings.Contains(m.status, "no Markdown search at") {
				t.Errorf("status %q", m.status)
			}
		})
	}
}

// ---- another origin ----

func TestAServiceOnAnotherOriginAsksFirstAndSendsNothingBeforeY(t *testing.T) {
	provider := newSvc(t, func(s *svc) { s.title = "Provider" })
	home := newSvc(t, func(s *svc) { s.title = "Home" })
	// home's page offers the provider's description in its Link header
	m := New(home.URL+"/", render.Glamour{Style: "notty"})
	m = drive(t, m, m.Init())
	m.services = servicesOf(pageWithLink{url: home.URL + "/", target: provider.URL + "/opensearch.xml", title: "Provider"}.page())
	if len(m.services) != 1 || !m.services[0].CrossOrigin {
		t.Fatalf("services %#v", m.services)
	}
	m = narrow(m, 100, 30)
	m, _ = pk(t, m, "S", "tab")
	if target(m) != "service" {
		t.Fatalf("target %q", target(m))
	}
	m, _ = pk(t, m, "q", "enter")
	f := footerOf(m)
	phost := strings.TrimPrefix(provider.URL, "http://")
	if !strings.Contains(f, "search is on "+phost) || !strings.Contains(f, "(y/n)") {
		t.Fatalf("the question is not asked: %q", f)
	}
	if provider.total() != 0 {
		t.Fatalf("something was sent before y: %v", provider.paths)
	}
	// n sends nothing and says so
	m, _ = pk(t, m, "n")
	if provider.total() != 0 || !strings.Contains(m.status, "search service is on another site ("+phost+"); not used") {
		t.Errorf("after n: requests %d, status %q", provider.total(), m.status)
	}
	// Esc is n too
	m, _ = pk(t, m, "S", "q", "enter", "esc")
	if provider.total() != 0 {
		t.Errorf("Esc sent something: %v", provider.paths)
	}
	// y allows that origin for the run
	m, _ = pk(t, m, "S", "q", "enter", "y")
	if provider.hits("/opensearch.xml") != 1 || provider.hits("/search") != 1 {
		t.Fatalf("after y: description %d, search %d", provider.hits("/opensearch.xml"), provider.hits("/search"))
	}
	if !strings.HasPrefix(m.view.Page.URL, provider.URL+"/search") {
		t.Errorf("the results are at %q", m.view.Page.URL)
	}
	// the results page is the provider's own, so its service is its own origin: no question
	m, _ = pk(t, m, "S", "r", "enter")
	if provider.hits("/search") != 2 || strings.Contains(footerOf(m), "send queries there") {
		t.Errorf("asked again for the provider's own page: %v", provider.paths)
	}
	// back on the page that named the provider, the origin allowed in this run is not asked about again
	m, _ = pk(t, m, "b", "b")
	m.services = servicesOf(pageWithLink{url: home.URL + "/", target: provider.URL + "/opensearch.xml", title: "Provider"}.page())
	before := provider.hits("/search")
	m, _ = pk(t, m, "S", "z", "enter")
	if strings.Contains(footerOf(m), "send queries there") || provider.hits("/search") != before+1 || !strings.Contains(m.view.Page.URL, "q=z") {
		t.Errorf("asked again in the same run, or did not search: %q, searches %d (was %d), at %s", footerOf(m), provider.hits("/search"), before, m.view.Page.URL)
	}
}

func TestTheAllowedOriginIsNotRememberedAcrossRuns(t *testing.T) {
	provider := newSvc(t)
	home := newSvc(t)
	fresh := func() Model {
		m := New(home.URL+"/", render.Glamour{Style: "notty"})
		m = drive(t, m, m.Init())
		m.services = servicesOf(pageWithLink{url: home.URL + "/", target: provider.URL + "/opensearch.xml", title: "P"}.page())
		return narrow(m, 100, 30)
	}
	m := fresh()
	m, _ = pk(t, m, "S", "tab", "q", "enter", "y")
	m2 := fresh()
	m2, _ = pk(t, m2, "S", "tab", "q", "enter")
	if !strings.Contains(footerOf(m2), "send queries there") {
		t.Errorf("a new run did not ask: %q", footerOf(m2))
	}
}

func TestADescriptionWhoseTemplatesPointElsewhereIsRefusedAndNothingIsSentThere(t *testing.T) {
	elsewhere := newSvc(t)
	s := newSvc(t, func(s *svc) { s.otherOrigin = elsewhere.URL })
	m := atSvc(t, s)
	m, _ = pk(t, m, "S", "tab", "q", "enter")
	if elsewhere.total() != 0 {
		t.Errorf("a query went to another origin: %v", elsewhere.paths)
	}
	if m.status == "" || !strings.Contains(m.status, "another site") && !strings.Contains(m.status, "no usable") {
		t.Errorf("status %q", m.status)
	}
}

func TestCtrlCQuitsFromTheQuestionAndTheOtherKeysAreIgnored(t *testing.T) {
	provider, home := newSvc(t), newSvc(t)
	m := New(home.URL+"/", render.Glamour{Style: "notty"})
	m = drive(t, m, m.Init())
	m.services = servicesOf(pageWithLink{url: home.URL + "/", target: provider.URL + "/opensearch.xml", title: "P"}.page())
	m, _ = pk(t, narrow(m, 100, 30), "S", "tab", "q", "enter")
	m, _ = pk(t, m, "x", "1", "tab", "/")
	if !strings.Contains(footerOf(m), "(y/n)") || provider.total() != 0 {
		t.Errorf("another key answered the question: %q", footerOf(m))
	}
	_, quit := pk(t, m, "ctrl+c")
	if !quit {
		t.Error("ctrl+c did not quit")
	}
}

// ---- the menu and keys ----

func TestTheSearchMenuRowOpensThePromptLikeTheKey(t *testing.T) {
	m := midHistory(t)
	m, _ = pk(t, m, "alt+s", "s")
	if target(m) != "page" || m.menuOpen() {
		t.Errorf("Search… from the menu: target %q menu %v", target(m), m.menuOpen())
	}
}

func TestSearchTextIsShownAsTextAndKeysDoNotLeakFromThePrompt(t *testing.T) {
	m := atSvc(t, newSvc(t))
	m, _ = pk(t, m, "S", "tab", "q", "1", ":", "?", "b", "o")
	if m.menuOpen() || m.infoOpen() || m.addrPrompt || m.num != "" || m.idx != 0 {
		t.Errorf("a key left the prompt: menu=%v info=%v addr=%v num=%q idx=%d", m.menuOpen(), m.infoOpen(), m.addrPrompt, m.num, m.idx)
	}
	if !strings.Contains(footerOf(m), "q1:?bo") {
		t.Errorf("the typed text: %q", footerOf(m))
	}
	_, quit := pk(t, m, "q")
	if quit {
		t.Error("q quit while a query was being typed")
	}
}

// ---- a page that offers a service by its header, built by hand ----

type pageWithLink struct{ url, target, title string }

func (p pageWithLink) page() *page.Page {
	return &page.Page{URL: p.url, Links: []fetch.Link{{Target: p.target, Rel: []string{"search"}, Type: "application/opensearchdescription+xml", Title: p.title}}}
}

var _ = tea.Quit
