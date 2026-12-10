package ui

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode"

	"github.com/rsdoiel/cmarkbrowser/internal/render"
)

var ownSequences = regexp.MustCompile(`\x1b\[[0-9;:]*m|\x1b\]8;[^\x00-\x1f\x7f]*(\x07|\x1b\\)`)

// The browser's screen holds no escape sequence of a page's: the page, its
// title, the footer naming a link, and a status quoting it.
func TestTheScreenHoldsNoEscapeFromAPage(t *testing.T) {
	const page = "---\ntitle: \"T\\e]0;owned\\a\\u202E\"\n---\n# H &#27;[5mx\n\nraw \x1b[5m \x1b]0;o\x07\n\n[l &#27;[5m](b%1b.md)\n"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/markdown")
		w.Write([]byte(page))
	}))
	t.Cleanup(srv.Close)
	m := New(srv.URL+"/p.md", render.Glamour{Style: "notty"})
	m = narrow(drive(t, m, m.Init()), 80, 20)
	check := func(what string, m Model) {
		t.Helper()
		out := m.View().Content
		if strings.Contains(out, "\x1b[5m") {
			t.Errorf("%s: the page's blink is on the screen: %q", what, out)
		}
		for _, r := range ownSequences.ReplaceAllString(out, "") {
			if r != '\n' && (unicode.IsControl(r) || r == '\u202e') {
				t.Errorf("%s: %U is on the screen: %q", what, r, out)
				return
			}
		}
	}
	check("page", m)
	f, _ := pk(t, m, "tab")
	check("link focused", f)
	f.status = "said \x1b]0;x\x07 \u202e"
	check("status", f)
}

// m names a page with no title by its first heading: the file must not take an
// escape sequence from it.
func TestABookmarkTakesNoEscapeFromAHeading(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/markdown")
		w.Write([]byte("# He\x1b]0;o\x07ad\n"))
	}))
	t.Cleanup(srv.Close)
	marks := filepath.Join(t.TempDir(), "bookmarks.md")
	m := New(srv.URL+"/p.md", render.Glamour{Style: "notty"}).WithBookmarks(marks)
	pk(t, narrow(drive(t, m, m.Init()), 80, 20), "m")
	b, err := os.ReadFile(marks)
	if err != nil || !strings.Contains(string(b), "He") || strings.ContainsAny(string(b), "\x1b\x07") {
		t.Errorf("%v: %q", err, b)
	}
}
