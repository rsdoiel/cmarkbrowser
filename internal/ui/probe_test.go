package ui

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/rsdoiel/cmarkbrowser/internal/render"
	"github.com/rsdoiel/cmarkfind/corpus"
	"github.com/rsdoiel/cmarkfind/index"
)

// The tests of cmarkbrowser DR-0007 items 1, 5 and 6 (T3 of plans/20261128-search-targets-plan.md):
// the probe a first S makes, the Site target (a site's published index), the
// Library that includes it, and services found by a site's files.
// A page that is only read costs nothing; Site and Library send no query to the
// site, and fetch only its index files.

var pubBuilt = time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)

// pubDocs are the pages a site publishes an index of, at addresses on base.
func pubDocs(base string) []index.Doc {
	return []index.Doc{
		{Address: base + "/river.md", Title: "River notes", Body: "# River\n\nThe river runs past the otter holt. Rivers flood in spring."},
		{Address: base + "/otters.md", Title: "Otters", Body: "# Otters\n\nOtters play in the river and in the sea."},
		{Address: base + "/fox.md", Title: "Foxes", Body: "# Foxes\n\nA quick brown fox."},
	}
}

func pubIndexDir(t *testing.T, docs []index.Doc) string {
	t.Helper()
	dir := t.TempDir()
	if err := index.Build(dir, docs, index.BuildOptions{Generation: 1, Built: pubBuilt}); err != nil {
		t.Fatal(err)
	}
	return dir
}

// pubSite is a web site that may publish an index under /cmarkfind/, name a
// search service by its Link header or by its well-known files, and count every
// request by path.
type pubSite struct {
	*httptest.Server
	mu       sync.Mutex
	paths    map[string]int
	files    map[string]string // exact paths: the well-known files
	indexDir string            // read at each request, so an index can be published after the server starts
	link     bool              // every response carries the Link header
	queries  []string
}

func (s *pubSite) hits(p string) int { s.mu.Lock(); defer s.mu.Unlock(); return s.paths[p] }
func (s *pubSite) under(prefix string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for p, c := range s.paths {
		if strings.HasPrefix(p, prefix) {
			n += c
		}
	}
	return n
}
func (s *pubSite) total() int { return s.under("/") }

// newPubSite is a site that publishes no index (see publish).
func newPubSite(t *testing.T, files map[string]string, link bool) *pubSite {
	t.Helper()
	s := &pubSite{paths: map[string]int{}, files: files, link: link}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.paths[r.URL.Path]++
		if r.URL.Path == "/search" {
			s.queries = append(s.queries, r.URL.Query().Get("q"))
		}
		s.mu.Unlock()
		if s.link {
			w.Header().Set("Link", `</opensearch.xml>; rel="search"; type="application/opensearchdescription+xml"; title="Pub"`)
		}
		s.mu.Lock()
		dir := s.indexDir
		s.mu.Unlock()
		switch {
		case strings.HasPrefix(r.URL.Path, "/cmarkfind/") && dir != "":
			http.StripPrefix("/cmarkfind", http.FileServer(http.Dir(dir))).ServeHTTP(w, r)
		case r.URL.Path == "/river.md" || r.URL.Path == "/otters.md" || r.URL.Path == "/fox.md":
			w.Header().Set("Content-Type", "text/markdown")
			fmt.Fprintf(w, "# Page %s\n\n[back](a.md)\n", r.URL.Path)
		case s.files[r.URL.Path] != "":
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, s.files[r.URL.Path])
		case r.URL.Path == "/opensearch.xml":
			w.Header().Set("Content-Type", "application/opensearchdescription+xml")
			fmt.Fprintf(w, `<?xml version="1.0"?><OpenSearchDescription xmlns="http://a9.com/-/spec/opensearch/1.1/"><ShortName>Pub</ShortName><Description>d</Description><Url type="text/markdown" template="http://%s/search?q={searchTerms}"/></OpenSearchDescription>`, r.Host)
		case r.URL.Path == "/search", r.URL.Path == "/find":
			w.Header().Set("Content-Type", "text/markdown")
			fmt.Fprintf(w, "# Service results\n\nHits 1 to 1 of 1\n\n- [A hit](http://%s/hit.md)\n", r.Host)
		case r.URL.Path == "/a.md":
			w.Header().Set("Content-Type", "text/markdown")
			fmt.Fprint(w, "# Home\n\nsite home page\n")
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(s.Close)
	return s
}

// publish builds an index of docs and serves it under /cmarkfind/.
func (s *pubSite) publish(t *testing.T, docs []index.Doc) *pubSite { return s.publishAt(t, docs, 1) }

// publishAt is publish with a generation.
func (s *pubSite) publishAt(t *testing.T, docs []index.Doc, gen uint64) *pubSite {
	t.Helper()
	dir := t.TempDir()
	if err := index.Build(dir, docs, index.BuildOptions{Generation: gen, Built: pubBuilt}); err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	s.indexDir = dir
	s.mu.Unlock()
	return s
}

// newPubSiteIndexed is a site that publishes an index of pubDocs.
func newPubSiteIndexed(t *testing.T, files map[string]string, link bool) *pubSite {
	t.Helper()
	s := newPubSite(t, files, link)
	return s.publish(t, pubDocs(s.URL))
}

func atPub(t *testing.T, s *pubSite) Model {
	t.Helper()
	m := New(s.URL+"/a.md", render.Glamour{Style: "notty"})
	m = drive(t, m, m.Init())
	return narrow(m, 100, 30)
}

// withLibrary is a model at the site with a corpus that holds an unrelated set.
func withLibrary(t *testing.T, s *pubSite) (Model, string) {
	t.Helper()
	f, db := fillAll(t)
	_ = f
	m := New(s.URL+"/a.md", render.Glamour{Style: "notty"})
	m = withCorpus(m, db)
	m = drive(t, m, m.Init())
	return narrow(m, 100, 30), db
}

// step presses a key and returns the model before the command it started has run.
func step(t *testing.T, m Model, k string) (Model, func() Model) {
	t.Helper()
	next, cmd := m.Update(keyOf(k))
	m = next.(Model)
	return m, func() Model {
		for cmd != nil {
			msg := cmd()
			nm, c := m.Update(msg)
			m, cmd = nm.(Model), c
		}
		return m
	}
}

func hitAddresses(m Model) []string {
	var out []string
	for _, l := range m.view.Links {
		out = append(out, l.URL)
	}
	return out
}

// ---- the probe ----

func TestAPageThatIsOnlyReadCostsOneRequestAndTheProbeRunsOnTheFirstS(t *testing.T) {
	s := newPubSiteIndexed(t, nil, false)
	m := atPub(t, s)
	if s.total() != 1 || s.hits("/a.md") != 1 {
		t.Fatalf("loading the page cost %d requests: %v", s.total(), s.paths)
	}
	m, _ = pk(t, m, "S")
	// cmarkfind.json is read by the index finder and by the service finder, so twice at most
	if n := s.hits("/.well-known/cmarkfind.json"); n < 1 || n > 2 || s.hits("/cmarkfind/manifest.json") != 1 || s.hits("/.well-known/bonbon.json") != 1 {
		t.Errorf("the probe asked for: %v", s.paths)
	}
	before := s.total()
	m, _ = pk(t, m, "esc", "S", "esc", "S")
	if s.total() != before {
		t.Errorf("a second S probed again: %v", s.paths)
	}
}

func TestWhileTheProbeRunsSiteAndServiceSayCheckingAndTabSkipsThem(t *testing.T) {
	s := newPubSiteIndexed(t, nil, false)
	m := atPub(t, s)
	m, finish := step(t, m, "S")
	if f := footerOf(m); !strings.Contains(f, "checking") {
		t.Errorf("no sign that the site is being checked: %q", f)
	}
	m, _ = pk(t, m, "tab")
	if target(m) != "page" {
		t.Errorf("Tab went to %q while the probe was running", target(m))
	}
	m = finish()
	if strings.Contains(footerOf(m), "checking") {
		t.Errorf("still checking after the probe: %q", footerOf(m))
	}
}

func TestAfterTheProbeASitesIndexIsASiteTargetAndTheNextSOpensOnIt(t *testing.T) {
	s := newPubSiteIndexed(t, nil, false)
	m := atPub(t, s)
	m, _ = pk(t, m, "S")
	if target(m) != "site" {
		t.Fatalf("the prompt is on %q: the site's index should be a target, and the first", target(m))
	}
	host := strings.TrimPrefix(s.URL, "http://")
	if f := footerOf(m); !strings.HasPrefix(f, "search index set ("+host) {
		t.Errorf("footer %q", f)
	}
	m, _ = pk(t, m, "esc", "S")
	if target(m) != "site" {
		t.Errorf("the first time the prompt opens on %q; Site is available and comes first", target(m))
	}
}

func TestASiteWithNothingPublishedHasNoSiteTargetAndNoComplaint(t *testing.T) {
	s := newPubSite(t, nil, false)
	m := atPub(t, s)
	m, _ = pk(t, m, "S", "tab", "tab")
	if target(m) != "page" {
		t.Errorf("target %q", target(m))
	}
	if m.status != "" {
		t.Errorf("a site that publishes nothing is not an error: %q", m.status)
	}
}

func TestAProbeThatFailsSaysWhyAndTheOtherTargetsStillWork(t *testing.T) {
	bad := newPubSiteIndexed(t, map[string]string{"/.well-known/cmarkfind.json": `{"index": "/cmarkfind/manifest.json", "index": "/x/manifest.json"}`}, false)
	m := atPub(t, bad)
	m, _ = pk(t, m, "S")
	if !strings.Contains(m.status, "cmarkfind.json") {
		t.Errorf("status %q", m.status)
	}
	m, _ = pk(t, m, "tab")
	if target(m) != "page" {
		t.Errorf("a failed probe left Site available: %q", target(m))
	}
	// an unreachable site
	gone := newPubSite(t, nil, false)
	m2 := atPub(t, gone)
	gone.Close()
	m2, _ = pk(t, m2, "S")
	if !strings.Contains(m2.status, "unreachable") {
		t.Errorf("status %q", m2.status)
	}
	m2 = typeText(t, m2, "x")
	m2, _ = pk(t, m2, "enter")
	if len(m2.matches) != 0 && m2.status == "" {
		t.Error("the page search did not work after a failed probe")
	}
}

// ---- Site ----

func TestSearchingTheSiteShowsItsIndexAsAResultsPageThatIsNotInHistory(t *testing.T) {
	s := newPubSiteIndexed(t, nil, false)
	histFile := filepath.Join(t.TempDir(), "history.md")
	m := New(s.URL+"/a.md", render.Glamour{Style: "notty"}).WithHistory(histFile)
	m = drive(t, m, m.Init())
	m = narrow(m, 100, 30)
	m, _ = pk(t, m, "S", "esc", "S")
	if target(m) != "site" {
		t.Fatalf("target %q", target(m))
	}
	m = typeText(t, m, "river")
	m, _ = pk(t, m, "enter")
	out := plain(m.View().Content)
	for _, want := range []string{"River notes", "Otters"} {
		if !strings.Contains(out, want) {
			t.Errorf("the results lack %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "Foxes") {
		t.Errorf("a page that does not match is listed:\n%s", out)
	}
	if len(m.view.Links) != 2 {
		t.Errorf("%d links for two hits", len(m.view.Links))
	}
	if b, _ := os.ReadFile(histFile); strings.Contains(string(b), "index:") {
		t.Errorf("the history file has the results page:\n%s", b)
	}
}

func TestTheSiteResultsAreRebuiltWhenBackReturnsToThem(t *testing.T) {
	s := newPubSiteIndexed(t, nil, false)
	m := atPub(t, s)
	m, _ = pk(t, m, "S", "esc", "S")
	m = typeText(t, m, "river")
	m, _ = pk(t, m, "enter")
	if !strings.Contains(plain(m.View().Content), "River notes") {
		t.Fatalf("no results:\n%s", plain(m.View().Content))
	}
	m, _ = pk(t, m, "1", "enter") // a hit: a real page on the site
	if !strings.Contains(m.view.Page.URL, "/river.md") && !strings.Contains(m.view.Page.URL, "/otters.md") {
		t.Fatalf("following a hit went to %q", m.view.Page.URL)
	}
	m, _ = pk(t, m, "b")
	if !strings.Contains(plain(m.View().Content), "River notes") || !strings.Contains(plain(m.View().Content), "Otters") {
		t.Errorf("back did not rebuild the results:\n%s", plain(m.View().Content))
	}
}

func TestSiteAndLibrarySendNoQueryToTheSiteAndFetchOnlyIndexFiles(t *testing.T) {
	s := newPubSiteIndexed(t, nil, true) // the site also offers a service
	m, db := withLibrary(t, s)
	_ = db
	m, _ = pk(t, m, "S", "esc", "S") // the probe, then Site
	for i := 0; i < 2; i++ {
		m, _ = pk(t, m, "tab") // Library
		if target(m) == "library" {
			break
		}
	}
	before := s.hits("/search") + s.hits("/opensearch.xml")
	m = typeText(t, m, "river")
	m, _ = pk(t, m, "enter")
	m, _ = pk(t, m, "S", "esc", "S")
	m = typeText(t, m, "otter")
	m, _ = pk(t, m, "enter")
	if after := s.hits("/search") + s.hits("/opensearch.xml"); after != before || s.hits("/search") != 0 {
		t.Errorf("a query or a description reached the service: /search %d, /opensearch.xml %d", s.hits("/search"), s.hits("/opensearch.xml"))
	}
	for p := range s.paths {
		ok := p == "/a.md" || p == "/robots.txt" || strings.HasPrefix(p, "/cmarkfind/") || strings.HasPrefix(p, "/.well-known/")
		if !ok {
			t.Errorf("an unexpected request: %s", p)
		}
	}
	if len(s.queries) != 0 {
		t.Errorf("queries reached the site: %v", s.queries)
	}
}

func TestSitePrefersTheLibrarysCopyOfTheSitesIndexAndAsksTheSiteForNoFile(t *testing.T) {
	ctx := context.Background()
	s := newPubSiteIndexed(t, nil, false)
	m, dbPath := withLibrary(t, s)
	// the Library holds a mirror of the site's index, under the site's key
	t.Setenv("CMARKFIND_INDEX", "")
	db, err := corpus.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	key := s.URL + "/.well-known/toc.opml"
	if _, err := db.AddRemoteSet(ctx, key, "mirror", s.URL+"/cmarkfind/manifest.json"); err != nil {
		t.Fatal(err)
	}
	db.Close()
	m, _ = pk(t, m, "S", "esc") // the probe
	shards := s.under("/cmarkfind/")
	m, _ = pk(t, m, "S")
	for i := 0; i < 5 && target(m) != "site"; i++ {
		m, _ = pk(t, m, "tab")
	}
	if target(m) != "site" {
		t.Fatalf("Site is not a target: %q", target(m))
	}
	if f := footerOf(m); !strings.Contains(f, "search index set (") {
		t.Errorf("the prompt does not say the library has it: %q", f)
	}
	m = typeText(t, m, "river")
	m, _ = pk(t, m, "enter")
	if s.under("/cmarkfind/") != shards {
		t.Errorf("the site was asked for index files although the library holds a copy: %d then %d", shards, s.under("/cmarkfind/"))
	}
	if !strings.Contains(plain(m.View().Content), "River notes") {
		t.Errorf("no results from the library's copy:\n%s", plain(m.View().Content))
	}
	// a Library search does not open the site's index either: the Library holds it already
	m, _ = pk(t, m, "S")
	for i := 0; i < 5 && target(m) != "library"; i++ {
		m, _ = pk(t, m, "tab")
	}
	m = typeText(t, m, "otter")
	m, _ = pk(t, m, "enter")
	if s.under("/cmarkfind/") != shards {
		t.Errorf("a Library search asked the site for index files: %d then %d", shards, s.under("/cmarkfind/"))
	}
}

func TestACorpusThatHoldsTheSitesSetMakesSiteATargetEvenWhenTheSitePublishesNothing(t *testing.T) {
	srv, _ := tocUISite(t)
	db := corpusFile(t)
	m := withCorpus(openTOC(t, srv, "/p/b.md"), db)
	m = press(t, m, "F") // fill: the Library now holds this site's set
	m, _ = pk(t, m, "S", "esc", "S")
	if target(m) != "site" {
		t.Fatalf("target %q: the Library's set of this site should make Site a target", target(m))
	}
	if f := footerOf(m); !strings.Contains(f, "search index set (") {
		t.Errorf("footer %q", f)
	}
}

// ---- Library ----

func TestLibraryMergesTheStoredSetsAndTheSitesIndexAsIfItWereStored(t *testing.T) {
	ctx := context.Background()
	s := newPubSiteIndexed(t, nil, false)
	m, dbPath := withLibrary(t, s)
	m, _ = pk(t, m, "S", "esc", "S") // probe
	for i := 0; i < 5 && target(m) != "library"; i++ {
		m, _ = pk(t, m, "tab")
	}
	if target(m) != "library" {
		t.Fatalf("Library is not a target: %q", target(m))
	}
	m = typeText(t, m, "river")
	m, _ = pk(t, m, "enter")
	got := hitAddresses(m)
	// what cmarkfind gives when the index is stored as a reference set
	t.Setenv("CMARKFIND_INDEX", "")
	db, err := corpus.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.AddRemoteSet(ctx, s.URL+"/.well-known/toc.opml", "reference", s.URL+"/cmarkfind/manifest.json"); err != nil {
		t.Fatal(err)
	}
	res, err := db.SearchWith(ctx, "river", corpus.SearchOptions{Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, h := range res.Hits {
		want = append(want, h.Address)
	}
	if len(got) == 0 || strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("the Library's results\n%v\nare not what a stored set gives\n%v", got, want)
	}
}

func TestLibraryWithoutAPublishedIndexIsTheCorpusSearchAsBefore(t *testing.T) {
	s := newPubSite(t, nil, false)
	m, _ := withLibrary(t, s)
	m, _ = pk(t, m, "S")
	if target(m) != "library" {
		t.Fatalf("target %q", target(m))
	}
	m = typeText(t, m, "post")
	m, _ = pk(t, m, "enter")
	if !strings.Contains(plain(m.View().Content), "3 hits") {
		t.Errorf("not the corpus results:\n%s", plain(m.View().Content))
	}
}

// ---- hostile index text ----

func TestAnIndexWhosePagesCarryMarkupMakesNoLinkOrControlCharacter(t *testing.T) {
	docs := []index.Doc{
		{Address: "http://pub.example/x.md", Title: "[click](http://evil.example/) <script>alert(1)</script>\x1b[31mred", Body: "# hostile\n\nriver [link](http://evil.example/) ![img](http://evil.example/i.png) <b>bold</b> \x1b]0;title\x07 river"},
		{Address: "http://pub.example/y.md", Title: "Plain", Body: "river water"},
	}
	s := newPubSite(t, nil, false)
	docs[0].Address, docs[1].Address = s.URL+"/x.md", s.URL+"/y.md"
	s.publish(t, docs)
	m := atPub(t, s)
	m, _ = pk(t, m, "S", "esc", "S")
	m = typeText(t, m, "river")
	m, _ = pk(t, m, "enter")
	raw := m.View().Content
	if strings.Contains(plain(raw), "\x1b") || strings.ContainsRune(plain(raw), 0x07) {
		t.Errorf("a control character from stored text reached the screen: %q", plain(raw))
	}
	if len(m.view.Links) != 2 {
		t.Errorf("%d links: stored text made a link of its own: %v", len(m.view.Links), hitAddresses(m))
	}
	for _, a := range hitAddresses(m) {
		if strings.Contains(a, "evil.example") {
			t.Errorf("a stored link was followed into the results: %s", a)
		}
	}
}

// ---- services found by the site's files ----

func TestAServiceNamedByBonbonJSONIsAServiceTargetAndItsQueryIsAppended(t *testing.T) {
	s := newPubSite(t, map[string]string{"/.well-known/bonbon.json": `{"urlSearch": "/find"}`}, false)
	m := atPub(t, s)
	m, _ = pk(t, m, "S", "esc", "S")
	for i := 0; i < 4 && target(m) != "service"; i++ {
		m, _ = pk(t, m, "tab")
	}
	if target(m) != "service" {
		t.Fatalf("target %q: bonbon.json's urlSearch should be a service", target(m))
	}
	m = typeText(t, m, "otters")
	m, _ = pk(t, m, "enter")
	if s.hits("/find") != 1 {
		t.Fatalf("/find asked %d times: %v", s.hits("/find"), s.paths)
	}
	if !strings.Contains(m.view.Page.URL, "/find?q=otters") {
		t.Errorf("results at %q", m.view.Page.URL)
	}
	if s.hits("/opensearch.xml") != 0 {
		t.Error("a description was fetched for a service that has none")
	}
}

func TestAServiceNamedByCmarkfindJSONSearchUsesItsDescription(t *testing.T) {
	s := newPubSite(t, map[string]string{"/.well-known/cmarkfind.json": `{"search": "/opensearch.xml"}`}, false)
	m := atPub(t, s)
	m, _ = pk(t, m, "S", "esc", "S")
	for i := 0; i < 4 && target(m) != "service"; i++ {
		m, _ = pk(t, m, "tab")
	}
	if target(m) != "service" {
		t.Fatalf("target %q", target(m))
	}
	m = typeText(t, m, "ferns")
	m, _ = pk(t, m, "enter")
	if s.hits("/opensearch.xml") != 1 || s.hits("/search") != 1 {
		t.Errorf("description %d, search %d", s.hits("/opensearch.xml"), s.hits("/search"))
	}
}

func TestAServiceOfTheHeaderIsFirstAndAFileServiceForTheSameAddressIsNotListedTwice(t *testing.T) {
	s := newPubSite(t, map[string]string{"/.well-known/cmarkfind.json": `{"search": "/opensearch.xml"}`}, true)
	m := atPub(t, s)
	m, _ = pk(t, m, "S", "esc")
	if len(m.services) != 1 {
		t.Errorf("services %#v", m.services)
	}
}

func TestTheProbeRunsOncePerOriginPerRunNotPerPage(t *testing.T) {
	s := newPubSiteIndexed(t, nil, false)
	m := atPub(t, s)
	m, _ = pk(t, m, "S", "esc")
	first := s.hits("/.well-known/cmarkfind.json")
	m.start = s.URL + "/a.md"
	m = drive(t, m, m.load(s.URL+"/a.md", -1, "link"))
	m, _ = pk(t, m, "S", "esc")
	if s.hits("/.well-known/cmarkfind.json") != first {
		t.Errorf("another page of the same site probed again: %v", s.paths)
	}
}

// A results page made here belongs to the site it was made for: pressing S on it
// searches that site again, with the same targets.
func TestSearchingAgainFromAResultsPageKeepsTheSitesTargets(t *testing.T) {
	s := newPubSiteIndexed(t, map[string]string{"/.well-known/bonbon.json": `{"urlSearch": "/find"}`}, true)
	m, _ := withLibrary(t, s)
	m, _ = pk(t, m, "S", "esc", "S")
	for i := 0; i < 5 && target(m) != "site"; i++ {
		m, _ = pk(t, m, "tab")
	}
	m = typeText(t, m, "river")
	m, _ = pk(t, m, "enter")
	if !strings.HasPrefix(m.view.Page.URL, "index:") {
		t.Fatalf("not on a results page: %q", m.view.Page.URL)
	}
	m, _ = pk(t, m, "S")
	seen := map[string]bool{target(m): true}
	for i := 0; i < 6; i++ {
		m, _ = pk(t, m, "tab")
		seen[target(m)] = true
	}
	for _, want := range []string{"page", "site", "library", "service"} {
		if !seen[want] {
			t.Errorf("from the results page the %s target is gone (saw %v)", want, seen)
		}
	}
	// the probe is not made again for the same site
	if n := s.hits("/.well-known/bonbon.json"); n != 1 {
		t.Errorf("bonbon.json asked %d times", n)
	}
	// and a service search from there goes to the site's service
	for i := 0; i < 6 && target(m) != "service"; i++ {
		m, _ = pk(t, m, "tab")
	}
	m = typeText(t, m, "ferns")
	m, _ = pk(t, m, "enter")
	if s.hits("/search") != 1 {
		t.Errorf("the service was asked %d times", s.hits("/search"))
	}
}

// indexDoc is a page of a published index.
func indexDoc(addr, title, body string) index.Doc {
	return index.Doc{Address: addr, Title: title, Body: "# " + title + "\n\n" + body}
}

// A real run showed the first S opening on Page or Library: the probe had not
// answered yet, so Site was not known. The prompt follows the answer, until the
// reader has chosen something.
func TestTheFirstSMovesToSiteWhenTheProbeAnswersIfTheReaderHasChosenNothing(t *testing.T) {
	s := newPubSiteIndexed(t, nil, false)
	m := atPub(t, s)
	m, finish := step(t, m, "S")
	if target(m) == "site" {
		t.Fatalf("the prompt was on site before the probe answered")
	}
	m = finish()
	if target(m) != "site" {
		t.Errorf("after the probe the first S is on %q, want site", target(m))
	}
}

func TestTheProbesAnswerDoesNotMovePromptTheReaderHasChosenOrTyped(t *testing.T) {
	// answer delivers the probe's answer to m after the reader has acted.
	answer := func(m Model, cmd tea.Cmd) Model {
		for cmd != nil {
			nm, c := m.Update(cmd())
			m, cmd = nm.(Model), c
		}
		return m
	}
	s := newPubSiteIndexed(t, nil, false)

	m := atPub(t, s)
	next, cmd := m.Update(keyOf("S"))
	m, _ = pk(t, next.(Model), "tab") // the reader chose: Tab skips site while it is checked
	chose := target(m)
	m = answer(m, cmd)
	if target(m) != chose {
		t.Errorf("the answer moved a prompt the reader had moved: %q to %q", chose, target(m))
	}

	m = atPub(t, s)
	next, cmd = m.Update(keyOf("S"))
	m, _ = pk(t, next.(Model), "h", "i")
	was := target(m)
	m = answer(m, cmd)
	if target(m) != was || m.searchText() != "hi" {
		t.Errorf("the answer moved a prompt with text typed: %q to %q, text %q", was, target(m), m.searchText())
	}
}
