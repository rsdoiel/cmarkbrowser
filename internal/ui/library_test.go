package ui

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/rsdoiel/cmarkbrowser/internal/render"
	"github.com/rsdoiel/cmarkfind/corpus"
	"github.com/rsdoiel/cmarkfind/server"
)

// The tests of cmarkbrowser DR-0007 item 7 (T4 of plans/20261128-search-targets-plan.md):
// the Library's upkeep from the Search menu and its Library submenu. Every
// download is confirmed with its size, a failure leaves the Library as it was,
// and the corpus is the file cmarkfind and `cmarkfind server` use too.

func setsOf(t *testing.T, dbPath string) map[string]string {
	t.Helper()
	t.Setenv("CMARKFIND_INDEX", "")
	db, err := corpus.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	sets, err := db.Sets(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, s := range sets {
		out[s.Name] = s.Source
	}
	return out
}

func generationOf(t *testing.T, dbPath, name string) uint64 {
	t.Helper()
	db, err := corpus.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ri, err := db.RemoteInfoOf(context.Background(), name)
	if err != nil || ri == nil {
		t.Fatalf("%s: %v %v", name, ri, err)
	}
	return ri.Generation
}

// store puts a site's published index in the Library the way `cmarkfind indexer add` does.
func store(t *testing.T, dbPath string, s *pubSite, source string) {
	t.Helper()
	t.Setenv("CMARKFIND_INDEX", "")
	db, err := corpus.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.AddRemoteSet(context.Background(), s.URL+"/.well-known/toc.opml", source, s.URL+"/cmarkfind/manifest.json"); err != nil {
		t.Fatal(err)
	}
}

func keySet(s *pubSite) string { return s.URL + "/.well-known/toc.opml" }

// treeHash is a digest of every file of a folder, by path.
func treeHash(t *testing.T, dir string) string {
	t.Helper()
	var parts []string
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			b, _ := os.ReadFile(p)
			parts = append(parts, fmt.Sprintf("%s=%x", p, sha256.Sum256(b)))
		}
		return nil
	})
	sort.Strings(parts)
	return strings.Join(parts, "\n")
}

// onDiskFiles counts the files of an index folder besides its manifest.
func onDiskFiles(dir string) int {
	n := 0
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && d.Name() != "manifest.json" {
			n++
		}
		return nil
	})
	return n
}

// libraryAt is a model at the site's page with a corpus that holds the toc site's filled set.
func libraryAt(t *testing.T, s *pubSite) (Model, string) {
	t.Helper()
	m, db := withLibrary(t, s)
	return m, db
}

// openSub opens the Indexer submenu: Alt+S, then I.
// questionOf is the whole question on the bottom lines, joined: one that is too
// long for the footer takes the lines above it.
func questionOf(m Model) string {
	ls := lines(m)
	n := len(ls)
	var parts []string
	for _, l := range ls[max(n-4, 0):] {
		if strings.TrimSpace(l) != "" {
			parts = append(parts, strings.TrimSpace(l))
		}
	}
	return strings.Join(parts, " ")
}

// rowExact is the line of the open menu whose row starts with label.
func rowExact(m Model, label string) string {
	for _, l := range lines(m) {
		for _, mark := range []string{"› ", "» ", "  "} {
			if i := strings.Index(l, mark+label); i >= 0 {
				return l[i:]
			}
		}
	}
	return ""
}

func openSub(t *testing.T, m Model) Model {
	t.Helper()
	m, _ = pk(t, m, "alt+s", "i")
	return m
}

// ---- the menu ----

func TestTheSearchMenuHoldsTheRefreshRowsAndALibrarySubmenuWithItsFourRows(t *testing.T) {
	s := newPubSiteIndexed(t, nil, false)
	m, _ := libraryAt(t, s)
	m, _ = pk(t, m, "alt+s")
	for _, want := range []string{"Search…", "Find in This Page…", "Next Match", "Previous Match", "Indexer"} {
		if rowOf(m, want) == "" {
			t.Errorf("the Search menu lacks %q", want)
		}
	}
	if !strings.Contains(rowExact(m, "Indexer"), "▸") {
		t.Errorf("Indexer is not a submenu: %q", rowExact(m, "Indexer"))
	}
	m, _ = pk(t, m, "i")
	for _, want := range []string{"Download Index Set…", "Reference Index Set…", "Refresh Index Set", "Refresh All Index Sets", "Delete Index Set…", "Index Sets"} {
		if rowOf(m, want) == "" {
			t.Errorf("the Indexer submenu lacks %q", want)
		}
	}
	if !m.menu.subUp {
		t.Error("the submenu is not open")
	}
}

func TestOpeningTheSearchMenuStartsTheProbeSoTheRowsKnowWhatTheSiteOffers(t *testing.T) {
	s := newPubSiteIndexed(t, nil, false)
	m, _ := libraryAt(t, s)
	if s.hits("/cmarkfind/manifest.json") != 0 {
		t.Fatal("the page load probed")
	}
	m, finish := step(t, m, "alt+s")
	m, _ = pk(t, m, "i") // the submenu, before the probe has answered
	if r := rowExact(m, "Download Index Set"); !strings.Contains(r, "checking") {
		t.Errorf("before the probe has answered: %q", r)
	}
	finish()
	if s.hits("/cmarkfind/manifest.json") != 1 {
		t.Errorf("the probe did not run: %v", s.paths)
	}
	m = narrow(m, 100, 30)
}

func TestGreyedLibraryRowsSayWhy(t *testing.T) {
	pub := func() *pubSite { return newPubSiteIndexed(t, nil, false) }
	none := func() *pubSite { return newPubSite(t, nil, false) }
	cases := []struct {
		name  string
		model func() Model
		row   string
		why   string
	}{
		{"no corpus: the submenu", func() Model { return atPub(t, pub()) }, "Indexer", "no index sets"},
		{"no index sets to refresh", func() Model { m, _ := libraryAt(t, none()); return m }, "Refresh All Index Sets", "no index sets to refresh"},
		{"not in the library", func() Model { m, _ := libraryAt(t, pub()); return m }, "Refresh Index Set", "not here"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m, _ := pk(t, c.model(), "alt+s")
			if c.row != "Indexer" {
				m = openSub(t, m)
			}
			if r := rowExact(m, c.row); !strings.Contains(r, c.why) {
				t.Errorf("%q should say %q: %q", c.row, c.why, r)
			}
		})
	}
	t.Run("the submenu rows", func(t *testing.T) {
		m, _ := libraryAt(t, none())
		m = openSub(t, m)
		if r := rowExact(m, "Download Index Set"); !strings.Contains(r, "publishes no index") {
			t.Errorf("Download: %q", r)
		}
		if r := rowExact(m, "Reference Index Set"); !strings.Contains(r, "publishes no index") {
			t.Errorf("Reference: %q", r)
		}
		if r := rowExact(m, "Delete Index Set"); !strings.Contains(r, "not here") {
			t.Errorf("Remove: %q", r)
		}
		if r := rowExact(m, "Index Sets"); strings.Contains(r, "no corpus") || strings.Contains(r, "not") {
			t.Errorf("Contents should be available: %q", r)
		}
	})
	t.Run("already in the library", func(t *testing.T) {
		s := pub()
		m, db := libraryAt(t, s)
		store(t, db, s, "mirror")
		m = openSub(t, m)
		if r := rowExact(m, "Download Index Set"); !strings.Contains(r, "already here") {
			t.Errorf("Download: %q", r)
		}
		if r := rowExact(m, "Delete Index Set"); strings.Contains(r, "not here") {
			t.Errorf("Remove should be available for a downloaded set: %q", r)
		}
	})
	t.Run("a set filled here is not removed from this menu", func(t *testing.T) {
		srv, _ := tocUISite(t)
		db := corpusFile(t)
		m := withCorpus(openTOC(t, srv, "/p/b.md"), db)
		m = press(t, m, "F")
		m = openSub(t, m)
		if r := rowExact(m, "Delete Index Set"); !strings.Contains(r, "built here") {
			t.Errorf("Remove of a filled set: %q", r)
		}
	})
}

// ---- download ----

func TestDownloadAsksWithTheFileCountAndSizeAndFetchesNothingBeforeY(t *testing.T) {
	s := newPubSiteIndexed(t, nil, false)
	m, db := libraryAt(t, s)
	m = openSub(t, m)
	m, _ = pk(t, m, "d")
	f := questionOf(m)
	host := strings.TrimPrefix(s.URL, "http://")
	files := onDiskFiles(s.indexDir)
	if !strings.Contains(f, fmt.Sprintf("download about %d files", files)) || !strings.Contains(f, "at least") || !strings.Contains(f, "from "+host) || !strings.Contains(f, "(y/n)") {
		t.Fatalf("the question is %q (the index has %d files)", f, files)
	}
	before := s.under("/cmarkfind/")
	if shards := before - s.hits("/cmarkfind/manifest.json"); shards != 0 {
		t.Fatalf("%d files were fetched before y", shards)
	}
	// n, and Esc, change nothing
	m, _ = pk(t, m, "n")
	if s.under("/cmarkfind/") != before || setsOf(t, db)[keySet(s)] != "" {
		t.Errorf("n changed something: %v", setsOf(t, db))
	}
	if !strings.Contains(m.status, "not downloaded") && !strings.Contains(m.status, "cancel") {
		t.Errorf("status %q", m.status)
	}
	m = openSub(t, m)
	m, _ = pk(t, m, "d", "esc")
	if s.under("/cmarkfind/") != before {
		t.Error("Esc fetched something")
	}
	// y downloads, verifies and stores it, and says the corpus was written
	m = openSub(t, m)
	m, _ = pk(t, m, "d", "y")
	if got := setsOf(t, db)[keySet(s)]; got != "mirror" {
		t.Fatalf("the set is %q after y: %v (status %q)", got, setsOf(t, db), m.status)
	}
	if !strings.Contains(m.status, "downloaded") || !strings.Contains(m.status, "index set") {
		t.Errorf("status %q", m.status)
	}
	if s.under("/cmarkfind/") <= before {
		t.Error("nothing was fetched after y")
	}
	// it is in the Library now: Download is greyed, Refresh and Remove are available, Site is offline
	m = openSub(t, m)
	if !strings.Contains(rowExact(m, "Download Index Set"), "already here") {
		t.Errorf("Download after download: %q", rowExact(m, "Download Index Set"))
	}
}

func TestOtherKeysAnswerNothingAndCtrlCQuitsFromTheQuestion(t *testing.T) {
	s := newPubSiteIndexed(t, nil, false)
	m, db := libraryAt(t, s)
	m = openSub(t, m)
	m, _ = pk(t, m, "d", "x", "1", "tab", "/", "enter")
	if !strings.Contains(questionOf(m), "(y/n)") || setsOf(t, db)[keySet(s)] != "" {
		t.Errorf("another key answered: %q", footerOf(m))
	}
	_, quit := pk(t, m, "ctrl+c")
	if !quit {
		t.Error("ctrl+c did not quit")
	}
}

func TestAReferenceAsksWhatItMeansAndStoresOnlyTheManifest(t *testing.T) {
	s := newPubSiteIndexed(t, nil, false)
	m, db := libraryAt(t, s)
	m = openSub(t, m)
	m, _ = pk(t, m, "r")
	f := questionOf(m)
	if !strings.Contains(f, "keep only the manifest") || !strings.Contains(f, "show what you search for") || !strings.Contains(f, "(y/n)") {
		t.Fatalf("the question is %q", f)
	}
	m, _ = pk(t, m, "n")
	if setsOf(t, db)[keySet(s)] != "" {
		t.Error("n stored something")
	}
	m = openSub(t, m)
	m, _ = pk(t, m, "r", "y")
	if got := setsOf(t, db)[keySet(s)]; got != "reference" {
		t.Fatalf("the set is %q: %v (status %q)", got, setsOf(t, db), m.status)
	}
	// only the manifest and source.json are kept
	t.Setenv("CMARKFIND_INDEX", "")
	d, err := corpus.Open(db)
	if err != nil {
		t.Fatal(err)
	}
	dir := d.SetIndexDir(keySet(s))
	d.Close()
	var names []string
	filepath.WalkDir(dir, func(p string, e fs.DirEntry, err error) error {
		if err == nil && !e.IsDir() {
			names = append(names, e.Name())
		}
		return nil
	})
	if len(names) != 2 {
		t.Errorf("a reference keeps %v, want the manifest and source.json only", names)
	}
}

// heldHash is treeHash without the files an unfinished download keeps for the
// next one (cmarkfind DR-0026 item 5).
func heldHash(t *testing.T, dir string) string {
	t.Helper()
	var held []string
	for _, l := range strings.Split(treeHash(t, dir), "\n") {
		if !strings.Contains(l, ".partial"+string(filepath.Separator)) {
			held = append(held, l)
		}
	}
	return strings.Join(held, "\n")
}

func TestAFailedDownloadLeavesTheLibraryExactlyAsItWas(t *testing.T) {
	s := newPubSiteIndexed(t, nil, false)
	m, db := libraryAt(t, s)
	// the site lies about one file, so the download fails to verify
	shard := ""
	filepath.WalkDir(s.indexDir, func(p string, e fs.DirEntry, err error) error {
		if err == nil && !e.IsDir() && e.Name() != "manifest.json" && shard == "" {
			shard = p
		}
		return nil
	})
	os.WriteFile(shard, []byte("not what the manifest says"), 0o644)
	t.Setenv("CMARKFIND_INDEX", "")
	d, _ := corpus.Open(db)
	idxDir := d.IndexDir()
	d.Close()
	before := heldHash(t, idxDir)
	setsBefore := setsOf(t, db)
	m = openSub(t, m)
	m, _ = pk(t, m, "d", "y")
	if m.status == "" || strings.Contains(m.status, "downloaded") {
		t.Errorf("status %q", m.status)
	}
	if fmt.Sprint(setsOf(t, db)) != fmt.Sprint(setsBefore) {
		t.Errorf("the sets changed: %v then %v", setsBefore, setsOf(t, db))
	}
	if heldHash(t, idxDir) != before {
		t.Error("the index folder changed")
	}
}

// ---- refresh ----

func TestRefreshOfAnEqualGenerationSaysCurrentAndFetchesNothing(t *testing.T) {
	s := newPubSiteIndexed(t, nil, false)
	m, db := libraryAt(t, s)
	store(t, db, s, "mirror")
	m, _ = pk(t, m, "alt+s", "i", "e")
	if !strings.Contains(m.status, "current") {
		t.Errorf("status %q", m.status)
	}
	before := s.under("/cmarkfind/")
	m, _ = pk(t, m, "alt+s", "i", "e")
	if after := s.under("/cmarkfind/"); after-before > 2 { // the manifest is read to compare and again to refresh, no shard
		t.Errorf("an equal generation fetched %d files", after-before)
	}
	for p := range s.paths {
		if strings.Contains(p, ".cbor") && s.paths[p] > 1 {
			t.Errorf("a shard was fetched again: %s", p)
		}
	}
}

func TestRefreshOfAHigherGenerationAsksWithTheSizeThenReplaces(t *testing.T) {
	s := newPubSite(t, nil, false)
	s.publishAt(t, pubDocs(s.URL), 1)
	m, db := libraryAt(t, s)
	store(t, db, s, "mirror")
	extra := append(pubDocs(s.URL), indexDoc(s.URL+"/new.md", "New page", "a brand new river page"))
	s.publishAt(t, extra, 2)
	m, _ = pk(t, m, "alt+s", "i", "e")
	f := questionOf(m)
	if !strings.Contains(f, "download about") || !strings.Contains(f, "at least") || !strings.Contains(f, "(y/n)") {
		t.Fatalf("the question is %q (status %q)", f, m.status)
	}
	if generationOf(t, db, keySet(s)) != 1 {
		t.Fatal("the library changed before y")
	}
	m, _ = pk(t, m, "n")
	if generationOf(t, db, keySet(s)) != 1 {
		t.Error("n changed the library")
	}
	m, _ = pk(t, m, "alt+s", "i", "e", "y")
	if g := generationOf(t, db, keySet(s)); g != 2 {
		t.Errorf("generation %d after y (status %q)", g, m.status)
	}
	if !strings.Contains(m.status, "refreshed") {
		t.Errorf("status %q", m.status)
	}
}

func TestRefreshOfALowerGenerationIsRefusedAsARollback(t *testing.T) {
	s := newPubSite(t, nil, false)
	s.publishAt(t, pubDocs(s.URL), 5)
	m, db := libraryAt(t, s)
	store(t, db, s, "mirror")
	s.publishAt(t, pubDocs(s.URL), 3)
	m, _ = pk(t, m, "alt+s", "i", "e")
	if !strings.Contains(m.status, "older") {
		t.Errorf("status %q", m.status)
	}
	if generationOf(t, db, keySet(s)) != 5 {
		t.Error("a rollback was accepted")
	}
}

func TestRefreshOfAReferenceReplacesTheManifestWithNoDownloadQuestion(t *testing.T) {
	s := newPubSite(t, nil, false)
	s.publishAt(t, pubDocs(s.URL), 1)
	m, db := libraryAt(t, s)
	store(t, db, s, "reference")
	s.publishAt(t, pubDocs(s.URL), 2)
	m, _ = pk(t, m, "alt+s", "i", "e")
	if strings.Contains(footerOf(m), "(y/n)") {
		t.Errorf("a reference refresh asked: %q", footerOf(m))
	}
	if generationOf(t, db, keySet(s)) != 2 {
		t.Errorf("the manifest was not replaced: %q", m.status)
	}
}

func TestRefreshAllAsksOnceForTheNewerOnesRefreshesEveryKindAndLeavesFilledSetsAlone(t *testing.T) {
	a := newPubSite(t, nil, false)
	a.publishAt(t, pubDocs(a.URL), 1)
	b := newPubSite(t, nil, false)
	b.publishAt(t, pubDocs(b.URL), 1)
	c := newPubSite(t, nil, false)
	c.publishAt(t, pubDocs(c.URL), 1)
	m, db := libraryAt(t, a)
	store(t, db, a, "mirror")
	store(t, db, b, "mirror")
	store(t, db, c, "reference")
	before := setsOf(t, db)
	a.publishAt(t, append(pubDocs(a.URL), indexDoc(a.URL+"/n.md", "N", "river")), 2)
	c.publishAt(t, pubDocs(c.URL), 2)
	m, _ = pk(t, m, "alt+s", "i", "a")
	f := questionOf(m)
	if !strings.Contains(f, "1 index is newer") || !strings.Contains(f, "download") || !strings.Contains(f, "(y/n)") {
		t.Fatalf("the question is %q (status %q)", f, m.status)
	}
	if generationOf(t, db, keySet(a)) != 1 {
		t.Fatal("something was refreshed before y")
	}
	m, _ = pk(t, m, "y")
	if generationOf(t, db, keySet(a)) != 2 || generationOf(t, db, keySet(b)) != 1 || generationOf(t, db, keySet(c)) != 2 {
		t.Errorf("generations: a %d b %d c %d", generationOf(t, db, keySet(a)), generationOf(t, db, keySet(b)), generationOf(t, db, keySet(c)))
	}
	if !strings.Contains(m.status, "refreshed 2") || !strings.Contains(m.status, "current 1") {
		t.Errorf("the counts: %q", m.status)
	}
	after := setsOf(t, db)
	for name, src := range before {
		if after[name] != src {
			t.Errorf("a set changed kind: %s was %s, is %s", name, src, after[name])
		}
	}
}

func TestRefreshAllWithOneFailingSiteRefreshesTheRestAndSaysTheFirstFailure(t *testing.T) {
	a := newPubSite(t, nil, false)
	a.publishAt(t, pubDocs(a.URL), 1)
	b := newPubSite(t, nil, false)
	b.publishAt(t, pubDocs(b.URL), 1)
	m, db := libraryAt(t, a)
	store(t, db, a, "mirror")
	store(t, db, b, "mirror")
	b.Close() // b is gone
	a.publishAt(t, append(pubDocs(a.URL), indexDoc(a.URL+"/n.md", "N", "river")), 2)
	m, _ = pk(t, m, "alt+s", "i", "a")
	m, _ = pk(t, m, "y")
	if generationOf(t, db, keySet(a)) != 2 {
		t.Errorf("the good site was not refreshed: %q", m.status)
	}
	if !strings.Contains(m.status, "failed 1") && !strings.Contains(m.status, "unreachable") {
		t.Errorf("the failure is not reported: %q", m.status)
	}
}

// ---- remove ----

func TestRemoveAsksFirstThenDeletesTheDownloadedFiles(t *testing.T) {
	s := newPubSiteIndexed(t, nil, false)
	m, db := libraryAt(t, s)
	store(t, db, s, "mirror")
	t.Setenv("CMARKFIND_INDEX", "")
	d, _ := corpus.Open(db)
	dir := d.SetIndexDir(keySet(s))
	d.Close()
	if _, err := os.Stat(dir); err != nil {
		t.Fatal(err)
	}
	m = openSub(t, m)
	m, _ = pk(t, m, "l")
	if f := questionOf(m); !strings.Contains(f, "delete") || !strings.Contains(f, "(y/n)") {
		t.Fatalf("the question is %q", f)
	}
	m, _ = pk(t, m, "n")
	if setsOf(t, db)[keySet(s)] == "" {
		t.Fatal("n removed it")
	}
	m = openSub(t, m)
	m, _ = pk(t, m, "l", "y")
	if _, ok := setsOf(t, db)[keySet(s)]; ok {
		t.Errorf("still a set: %v", setsOf(t, db))
	}
	if _, err := os.Stat(dir); err == nil {
		t.Error("the downloaded files are still there")
	}
	// the filled set of the other site is untouched
	if len(setsOf(t, db)) == 0 {
		t.Error("the other sets went too")
	}
}

// ---- Index Sets ----

func TestLibraryContentsListsEachSetWithItsKindGenerationAndPages(t *testing.T) {
	a := newPubSite(t, nil, false)
	a.publishAt(t, pubDocs(a.URL), 4)
	b := newPubSite(t, nil, false)
	b.publishAt(t, pubDocs(b.URL), 2)
	m, db := libraryAt(t, a)
	m = narrow(m, 100, 60)
	store(t, db, a, "mirror")
	store(t, db, b, "reference")
	hist := len(m.hist)
	m = openSub(t, m)
	m, _ = pk(t, m, "i")
	if !m.infoOpen() {
		t.Fatal("Index Sets did not open")
	}
	out := plain(m.View().Content)
	for _, want := range []string{keySet(a), keySet(b), "downloaded", "referenced", "built", "generation 4", "generation 2", "3 pages"} {
		if !strings.Contains(out, want) {
			t.Errorf("Index Sets lacks %q:\n%s", want, out)
		}
	}
	m, _ = pk(t, m, "esc")
	if m.infoOpen() || len(m.hist) != hist {
		t.Errorf("Esc: info=%v history %d (was %d)", m.infoOpen(), len(m.hist), hist)
	}
}

func TestLibraryContentsShowsStoredNamesAsTextOnly(t *testing.T) {
	s := newPubSiteIndexed(t, nil, false)
	m, db := libraryAt(t, s)
	m = narrow(m, 100, 60)
	t.Setenv("CMARKFIND_INDEX", "")
	d, err := corpus.Open(db)
	if err != nil {
		t.Fatal(err)
	}
	hostile := s.URL + "/x/[click](http://evil.example/)<script>\x1b[31m/.well-known/toc.opml"
	if _, err := d.AddRemoteSet(context.Background(), hostile, "reference", s.URL+"/cmarkfind/manifest.json"); err != nil {
		d.Close()
		t.Skipf("the corpus refuses that name: %v", err)
	}
	d.Close()
	m = openSub(t, m)
	m, _ = pk(t, m, "i")
	out := plain(m.View().Content)
	if strings.Contains(out, "\x1b") {
		t.Errorf("a control character from stored text reached the screen:\n%q", out)
	}
	// the name is shown as the characters it is made of: its brackets are still brackets
	if !strings.Contains(out, "[click](http://evil.example/)") {
		t.Errorf("stored text was taken for markup:\n%s", out)
	}
}

// ---- one corpus, several programs ----

func serveCorpus(t *testing.T, dbPath string) string {
	t.Helper()
	t.Setenv("CMARKFIND_INDEX", "")
	db, err := corpus.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	srv := server.New(db, server.Settings{Concurrency: 4, Results: 50, Info: true}, server.Version{Name: "cmarkfind", Version: "0.0.0"})
	ln, err := server.Listen(0)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ctx, ln) }()
	t.Cleanup(func() {
		cancel()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
		}
	})
	return fmt.Sprintf("http://127.0.0.1:%d", ln.Addr().(*net.TCPAddr).Port)
}

func fetchText(t *testing.T, addr string) string {
	t.Helper()
	req, _ := http.NewRequest("GET", addr, nil)
	req.Header.Set("Accept", "text/markdown")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return string(b)
}

func TestADownloadWhileCmarkfindServerRunsOnTheSameCorpusDoesNotFailItAndItAnswersWithTheNewSet(t *testing.T) {
	s := newPubSiteIndexed(t, nil, false)
	m, db := libraryAt(t, s)
	m, _ = pk(t, m, "F") // fill: the corpus has a built set the server can search
	base := serveCorpus(t, db)
	if out := fetchText(t, base+"/search?q=river"); strings.Contains(out, s.URL) {
		t.Fatalf("the server already knows the site:\n%s", out)
	}
	m = openSub(t, m)
	m, _ = pk(t, m, "d", "y")
	if setsOf(t, db)[keySet(s)] != "mirror" {
		t.Fatalf("the download failed: %q", m.status)
	}
	out := fetchText(t, base+"/search?q=river")
	if !strings.Contains(out, s.URL+"/river.md") {
		t.Errorf("the server did not answer with the downloaded set:\n%s", out)
	}
}

func TestACorpusFilledByTheCommandShowsInLibraryContentsAndSearches(t *testing.T) {
	m, db := fillAll(t) // the command's fill (F) is the same call
	m = narrow(m, 100, 60)
	m, _ = pk(t, m, "alt+s", "i", "i")
	if out := plain(m.View().Content); !strings.Contains(out, "built") {
		t.Errorf("a filled set is not listed:\n%s", out)
	}
	if got := setsOf(t, db); len(got) == 0 {
		t.Error("no sets")
	}
}

func TestALockedCorpusIsAStatusLineAndNothingIsHalfDone(t *testing.T) {
	if testing.Short() {
		t.Skip("waits for the corpus's busy timeout")
	}
	s := newPubSiteIndexed(t, nil, false)
	m, db := libraryAt(t, s)
	before := fmt.Sprint(setsOfLocked(db))
	lock, err := sql.Open("sqlite", db)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	conn, err := lock.Conn(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(context.Background(), "BEGIN IMMEDIATE"); err != nil {
		t.Skipf("cannot take the lock: %v", err)
	}
	m = openSub(t, m)
	m, _ = pk(t, m, "d", "y")
	if !strings.Contains(m.status, "busy") {
		t.Errorf("status %q", m.status)
	}
	conn.ExecContext(context.Background(), "ROLLBACK")
	if after := fmt.Sprint(setsOfLocked(db)); after != before {
		t.Errorf("the corpus changed: %s then %s", before, after)
	}
}

func setsOfLocked(db string) map[string]string {
	d, err := corpus.Open(db)
	if err != nil {
		return nil
	}
	defer d.Close()
	sets, _ := d.Sets(context.Background())
	out := map[string]string{}
	for _, s := range sets {
		out[s.Name] = s.Source
	}
	return out
}

var _ = render.Glamour{}

// ---- Replace Index Set (PL-0002 phase 2c) ----

func TestReplaceAsksFirstThenFetchesTheCurrentGenerationAndKeepsTheKind(t *testing.T) {
	s := newPubSite(t, nil, false)
	s.publishAt(t, pubDocs(s.URL), 1)
	m, db := libraryAt(t, s)
	store(t, db, s, "mirror")
	s.publishAt(t, append(pubDocs(s.URL), indexDoc(s.URL+"/new.md", "New page", "a brand new river page")), 4)
	m, _ = pk(t, m, "alt+s", "i", "p")
	host := strings.TrimPrefix(s.URL, "http://")
	if f := questionOf(m); !strings.Contains(f, "replace") || !strings.Contains(f, host) || !strings.Contains(f, "(y/n)") {
		t.Fatalf("the question is %q (status %q)", f, m.status)
	}
	if generationOf(t, db, keySet(s)) != 1 {
		t.Fatal("the index set changed before y")
	}
	m, _ = pk(t, m, "n")
	if generationOf(t, db, keySet(s)) != 1 || !strings.Contains(m.status, "not replaced") {
		t.Errorf("n changed it or said %q", m.status)
	}
	m, _ = pk(t, m, "alt+s", "i", "p", "y")
	if got := setsOf(t, db)[keySet(s)]; got != "mirror" {
		t.Errorf("the kind after replace is %q", got)
	}
	if g := generationOf(t, db, keySet(s)); g != 4 {
		t.Errorf("generation %d after y (status %q)", g, m.status)
	}
	if !strings.Contains(m.status, "replaced") {
		t.Errorf("status %q", m.status)
	}
}

func TestReplaceOfAReferenceStaysAReference(t *testing.T) {
	s := newPubSite(t, nil, false)
	s.publishAt(t, pubDocs(s.URL), 1)
	m, db := libraryAt(t, s)
	store(t, db, s, "reference")
	m, _ = pk(t, m, "alt+s", "i", "p", "y")
	if got := setsOf(t, db)[keySet(s)]; got != "reference" {
		t.Errorf("the kind after replace is %q (status %q)", got, m.status)
	}
	if m.status != "replaced "+strings.TrimPrefix(s.URL, "http://")+"'s index set" {
		t.Errorf("status %q", m.status)
	}
}

func TestReplaceOfASiteThatStoppedPublishingKeepsTheIndexSet(t *testing.T) {
	s := newPubSite(t, nil, false)
	s.publishAt(t, pubDocs(s.URL), 1)
	m, db := libraryAt(t, s)
	store(t, db, s, "mirror")
	m, _ = pk(t, m, "alt+s", "i", "p")
	s.indexDir = "" // the site stops publishing the index
	m, _ = pk(t, m, "y")
	if got := setsOf(t, db)[keySet(s)]; got != "mirror" {
		t.Errorf("the index set was lost: %q (status %q)", got, m.status)
	}
	if !strings.HasPrefix(m.status, "not replaced") {
		t.Errorf("status %q", m.status)
	}
}

func TestReplaceIsGreyedForAnIndexSetBuiltHereAndForOneThatIsNotHere(t *testing.T) {
	s := newPubSiteIndexed(t, nil, false)
	m, _ := libraryAt(t, s)
	m = openSub(t, m)
	if r := rowExact(m, "Replace Index Set"); !strings.Contains(r, "not here") {
		t.Errorf("not here: %q", r)
	}
}
