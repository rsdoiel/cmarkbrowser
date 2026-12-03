package ui

import (
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
)

// F obeys a site's signals to stop (cmarkfind DR-0027), and says why a build
// did not happen.

// buildAgainst presses F on a table-of-contents site where path answers status,
// and returns the status line and the requests for listed pages the build made.
func buildAgainst(t *testing.T, path string, status int) (string, int, string) {
	t.Helper()
	srv, _ := tocUISite(t)
	next := srv.Config.Handler
	var on atomic.Bool
	var pages atomic.Int32
	srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if on.Load() && strings.HasPrefix(r.URL.Path, "/blog/") {
			pages.Add(1)
		}
		if on.Load() && r.URL.Path == path {
			w.WriteHeader(status)
			return
		}
		next.ServeHTTP(w, r)
	})
	db := corpusFile(t)
	m := withCorpus(openTOC(t, srv, "/p/b.md"), db)
	on.Store(true)
	m = press(t, m, "F")
	return m.status, int(pages.Load()), db
}

func TestFStopsWhenRobotsTxtAnswers429(t *testing.T) {
	status, pages, _ := buildAgainst(t, "/robots.txt", http.StatusTooManyRequests)
	if pages != 0 || !strings.Contains(status, "429") {
		t.Errorf("%d pages asked for, status %q", pages, status)
	}
}

func TestFSaysWhyABuildWasStopped(t *testing.T) {
	status, _, _ := buildAgainst(t, "/p/c.md", http.StatusTooManyRequests)
	if !strings.HasPrefix(status, "build stopped, nothing written: ") || !strings.Contains(status, "429") {
		t.Errorf("status %q", status)
	}
}

func TestFSaysWhyAPageFailureKeptASiteFromBeingBuilt(t *testing.T) {
	status, _, _ := buildAgainst(t, "/p/c.md", http.StatusInternalServerError)
	if !strings.HasPrefix(status, "not built from ") || !strings.Contains(status, "1 failed") || !strings.Contains(status, "500") {
		t.Errorf("status %q", status)
	}
}

// A lookup the site stopped is not a page that no table of contents lists.
func TestFSaysWhyTheTableOfContentsLookupWasStopped(t *testing.T) {
	srv, _ := tocUISite(t)
	next := srv.Config.Handler
	srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/.well-known/toc.opml" {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		next.ServeHTTP(w, r)
	})
	m := withCorpus(openTOC(t, srv, "/p/b.md"), corpusFile(t))
	m = press(t, m, "F")
	if !strings.Contains(m.status, "503") || strings.Contains(m.status, "no table of contents lists") {
		t.Errorf("status %q", m.status)
	}
}

// Nor is it a page with no next or previous.
func TestNextAndPreviousSayWhyTheTableOfContentsLookupWasStopped(t *testing.T) {
	for _, key := range []string{"]", "["} {
		srv, _ := tocUISite(t)
		next := srv.Config.Handler
		srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/.well-known/toc.opml" {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			next.ServeHTTP(w, r)
		})
		m := press(t, openTOC(t, srv, "/p/b.md"), key)
		if !strings.Contains(m.status, "503") || strings.Contains(m.status, "no table of contents lists") {
			t.Errorf("%s: status %q", key, m.status)
		}
	}
}
