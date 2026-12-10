package ui

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rsdoiel/cmarkbrowser/internal/bbsync"
)

const bonbonB = `<?xml version="1.0"?>
<opml version="2.0"><head><title>Bookmarks</title></head><body><outline text="From BonBon" url="https://b.example/" type="bookmark"/></body></opml>`

const mineA = "# Bookmarks\n\n- [From here](https://a.example/)\n"

// syncing opens a page with a bookmarks file and a BonBon file in a clean home.
func syncing(t *testing.T, state bbsync.State) (m Model, md, bb string) {
	t.Helper()
	cleanHome(t)
	base, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	bb = filepath.Join(base, "BonBon", "bookmarks.opml")
	os.MkdirAll(filepath.Dir(bb), 0o700)
	os.WriteFile(bb, []byte(bonbonB), 0o600)
	md = "bookmarks.md"
	os.WriteFile(md, []byte(mineA), 0o644)
	srv := bookmarkSite(t, "")
	m = openDefault(t, srv.URL+"/page.md", func(m Model) Model {
		return m.WithBookmarks(md).withDetect(func() bbsync.State { return state })
	})
	return m, md, bb
}

func text(path string) string { b, _ := os.ReadFile(path); return string(b) }

func screen(m Model) string { return plain(m.View().Content) }

func wantScreen(t *testing.T, m Model, words ...string) {
	t.Helper()
	s := screen(m)
	for _, w := range words {
		if !strings.Contains(s, w) {
			t.Errorf("no %q on the screen:\n%s", w, s)
		}
	}
}

func notWritten(t *testing.T, md, bb string) {
	t.Helper()
	if text(md) != mineA || text(bb) != bonbonB {
		t.Errorf("written:\n%s\n%s", text(md), text(bb))
	}
}

func TestSyncShowsThePreviewAndYAppliesIt(t *testing.T) {
	m, md, bb := syncing(t, bbsync.NotRunning)
	hist := len(m.hist)
	m, _ = pk(t, m, "alt+b", "c")
	wantScreen(t, m, "Sync Bookmarks", "From BonBon", "https://a.example/", "apply these changes? (y/n)")
	notWritten(t, md, bb)
	m, _ = pk(t, m, "j", "m", "y")
	if !strings.Contains(text(md), "b.example") || !strings.Contains(text(bb), "a.example") {
		t.Fatalf("not applied:\n%s", screen(m))
	}
	wantScreen(t, m, "synchronized", "Good")
	if len(m.hist) != hist {
		t.Errorf("the preview joined the history: %v", m.hist)
	}
	m, _ = pk(t, m, "alt+b", "c")
	wantScreen(t, m, "nothing to do", "Good")
}

func TestSyncCancelled(t *testing.T) {
	for _, k := range []string{"n", "esc", "q"} {
		m, md, bb := syncing(t, bbsync.NotRunning)
		m, _ = pk(t, m, "alt+b", "c", k)
		notWritten(t, md, bb)
		wantScreen(t, m, "nothing was changed", "Good")
	}
	m, md, bb := syncing(t, bbsync.NotRunning)
	if _, quit := pk(t, m, "alt+b", "c", "q"); quit {
		t.Error("q quit: in the preview it cancels (DR-0009 item 13)")
	}
	notWritten(t, md, bb)
}

func TestSyncWithBonBonRunningOrUnknown(t *testing.T) {
	m, md, bb := syncing(t, bbsync.Running)
	m, _ = pk(t, m, "alt+b", "c")
	wantScreen(t, m, "quit BonBon", "From BonBon")
	m, _ = pk(t, m, "y")
	notWritten(t, md, bb)
	// only the bookmarks file needs a change
	os.WriteFile(md, []byte("# Bookmarks\n"), 0o644)
	m, _ = pk(t, m, "esc", "alt+b", "c", "y")
	if !strings.Contains(text(md), "b.example") || text(bb) != bonbonB {
		t.Errorf("%s\n%s", text(md), screen(m))
	}
	u, _, _ := syncing(t, bbsync.Unknown)
	u, _ = pk(t, u, "alt+b", "c")
	wantScreen(t, u, "is BonBon closed?")
}

func TestSyncReloadsTheBookmarksPage(t *testing.T) {
	m, _, _ := syncing(t, bbsync.NotRunning)
	m, _ = pk(t, m, "B")
	hist := len(m.hist)
	m, _ = pk(t, m, "alt+b", "c", "y")
	wantScreen(t, m, "From BonBon", "synchronized")
	if len(m.hist) != hist {
		t.Errorf("history grew: %v", m.hist)
	}
}

func TestSyncAfterBonBonSavedOverInTheBrowser(t *testing.T) {
	for k, check := range map[string]func(md, bb string) bool{
		"r": func(md, bb string) bool {
			return strings.Contains(md, "a.example") && strings.Contains(bb, "a.example")
		},
		"d": func(md, bb string) bool {
			return !strings.Contains(md, "a.example") && !strings.Contains(bb, "a.example")
		},
		"esc": func(md, bb string) bool {
			return strings.Contains(md, "a.example") && !strings.Contains(bb, "a.example")
		},
	} {
		m, md, bb := syncing(t, bbsync.NotRunning)
		m, _ = pk(t, m, "alt+b", "c", "y")
		os.WriteFile(bb, []byte(bonbonB), 0o600)
		m, _ = pk(t, m, "alt+b", "c")
		wantScreen(t, m, "saved over", "r restore", "Gone from BonBon", "https://a.example/")
		if strings.Contains(screen(m), "Changes to") {
			t.Errorf("changes listed before the answer:\n%s", screen(m))
		}
		m, _ = pk(t, m, "y") // not an answer to this question
		if text(bb) != bonbonB {
			t.Fatal("y answered the question")
		}
		m, _ = pk(t, m, k)
		if k != "esc" {
			wantScreen(t, m, "apply these changes? (y/n)")
			m, _ = pk(t, m, "y")
		}
		if !check(text(md), text(bb)) {
			t.Errorf("%s:\n%s\n%s", k, text(md), screen(m))
		}
	}
}

func TestSyncSaysWhatStopsItAndStaysOnThePage(t *testing.T) {
	m, _, bb := syncing(t, bbsync.NotRunning)
	os.Remove(bb)
	m, _ = pk(t, m, "alt+b", "c")
	wantScreen(t, m, "sync: BonBon's bookmarks file", "Good")
	// a file changed after the preview
	m, md, bb := syncing(t, bbsync.NotRunning)
	m, _ = pk(t, m, "alt+b", "c")
	os.WriteFile(md, []byte(mineA+"typed\n"), 0o644)
	m, _ = pk(t, m, "y")
	wantScreen(t, m, "changed since the preview", "Good")
	if text(bb) != bonbonB {
		t.Error("written")
	}
}

func TestTheSyncPreviewWrapsAndSurvivesAResize(t *testing.T) {
	m, _, _ := syncing(t, bbsync.NotRunning)
	m, _ = pk(t, m, "alt+b", "c")
	m = narrow(m, 30, 40)
	wantScreen(t, m, "From BonBon")
	if !strings.Contains(strings.ReplaceAll(screen(m), "\n", ""), "apply these changes?") {
		t.Errorf("the question is cut:\n%s", screen(m))
	}
	for _, l := range lines(m) {
		if len([]rune(l)) > 30 {
			t.Errorf("too wide: %q", l)
		}
	}
}

func TestTheBonBonFileCanBeNamed(t *testing.T) {
	m, md, bb := syncing(t, bbsync.NotRunning)
	other := filepath.Join(t.TempDir(), "other.opml")
	os.Rename(bb, other)
	m = m.WithBonBon(other)
	m, _ = pk(t, m, "alt+b", "c", "y")
	if !strings.Contains(text(md), "b.example") || !strings.Contains(text(other), "a.example") {
		t.Errorf("%s", screen(m))
	}
}

// ---- Build Bookmarks Index Set

func bookmarked(t *testing.T) (m Model, db, md string) {
	t.Helper()
	cleanHome(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		word := map[string]string{"/one.md": "badgers", "/two.md": "otters"}[r.URL.Path]
		if word == "" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/markdown")
		w.Write([]byte("# " + word + "\n\nAll about " + word + ".\n"))
	}))
	t.Cleanup(srv.Close)
	md = "bookmarks.md"
	os.WriteFile(md, []byte("- [One]("+srv.URL+"/one.md)\n- [Two]("+srv.URL+"/two.md)\n- [Gone]("+srv.URL+"/no.md)\n"), 0o644)
	db = corpusFile(t)
	m = openDefault(t, srv.URL+"/one.md", func(m Model) Model { return withCorpus(m.WithBookmarks(md), db) })
	return m, db, md
}

func TestBuildBookmarksIndexSet(t *testing.T) {
	m, db, _ := bookmarked(t)
	m, _ = pk(t, m, "alt+b", "i")
	wantScreen(t, m, "built 2 pages into the bookmarks index set", "1 missing")
	res := searchCorpus(t, db, "otters")
	if len(res.Hits) != 1 {
		t.Fatalf("%+v", res)
	}
}

func TestABookmarksIndexSetFromAnotherFileSaysWhy(t *testing.T) {
	m, _, md := bookmarked(t)
	m, _ = pk(t, m, "alt+b", "i")
	other := filepath.Join(t.TempDir(), "other.md")
	os.WriteFile(other, []byte(text(md)), 0o644)
	m = m.WithBookmarks(other)
	m, _ = pk(t, m, "alt+b", "i")
	if !strings.Contains(m.status, "not built") || !strings.Contains(m.status, "cmarkfind indexer delete bookmarks") {
		t.Errorf("%q", m.status)
	}
}

func TestBuildBookmarksIndexSetIsGreyedWithAReason(t *testing.T) {
	m, db, md := bookmarked(t)
	item := func() menuItem {
		for _, it := range defaultMenus()[4].Items {
			if it.Label == "Build Bookmarks Index Set" {
				return it
			}
		}
		t.Fatal("no row")
		return menuItem{}
	}()
	if r := m.reasonFor(item); r != "" {
		t.Errorf("greyed: %s", r)
	}
	os.Remove(md)
	if r := m.reasonFor(item); r != "no bookmarks file" {
		t.Errorf("%q", r)
	}
	m.corpusPath = ""
	if r := m.reasonFor(item); r != "no index sets" {
		t.Errorf("%q", r)
	}
	n := withCorpus(m, db)
	os.WriteFile(md, []byte("- [x](https://x.example/)\n"), 0o644)
	n.filling = true
	next, cmd := item.Run(n)
	if cmd != nil || !strings.Contains(next.(Model).status, "already running") {
		t.Errorf("%q", next.(Model).status)
	}
}

func TestABuildThatReadsNothingSaysSo(t *testing.T) {
	m, _, md := bookmarked(t)
	m, _ = pk(t, m, "alt+b", "i")
	os.WriteFile(md, []byte("- [gone](http://127.0.0.1:1/x.md)\n"), 0o644)
	m, _ = pk(t, m, "alt+b", "i")
	if !strings.Contains(m.status, "not built") || !strings.Contains(m.status, "kept") {
		t.Errorf("%q", m.status)
	}
	os.WriteFile(md, []byte("# nothing\n"), 0o644)
	m, _ = pk(t, m, "alt+b", "i")
	if !strings.Contains(m.status, "no web links") || !strings.Contains(m.status, "removed") {
		t.Errorf("%q", m.status)
	}
}

func TestAPageWithNoTitleIsBookmarkedByItsFirstHeading(t *testing.T) {
	cleanHome(t)
	srv := bookmarkSite(t, "")
	os.WriteFile("bookmarks.md", []byte("# Bookmarks\n"), 0o644)
	m := openDefault(t, srv.URL+"/other.md", func(m Model) Model { return m.WithBookmarks("bookmarks.md") })
	m, _ = pk(t, m, "m")
	if got := text("bookmarks.md"); !strings.Contains(got, "- [Other page]("+srv.URL+"/other.md)") {
		t.Errorf("%s\n%s", got, m.status)
	}
	// front matter still wins
	g := openDefault(t, srv.URL+"/page.md", func(m Model) Model { return m.WithBookmarks("bookmarks.md") })
	pk(t, g, "m")
	if got := text("bookmarks.md"); !strings.Contains(got, "- [A Good Page](") {
		t.Errorf("%s", got)
	}
}
