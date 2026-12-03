package ui

import (
	"net/http"
	"sync"
	"testing"
	"time"
)

// The probe a first S makes is paced as the reading of a published index is,
// and obeys robots.txt (cmarkfind DR-0026).
func TestTheProbeIsPacedAndReadsRobotsOnce(t *testing.T) {
	slept := waits(t)
	s := newPubSiteIndexed(t, nil, false)
	var mu sync.Mutex
	var asked []string
	agents := map[string]string{}
	next := s.Config.Handler
	s.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/a.md" {
			mu.Lock()
			asked = append(asked, r.URL.Path)
			agents[r.URL.Path] = r.UserAgent()
			mu.Unlock()
		}
		next.ServeHTTP(w, r)
	})
	m := atPub(t, s)
	before := len(slept())
	start := time.Now()
	_, _ = pk(t, m, "S")
	mu.Lock()
	defer mu.Unlock()
	n := len(slept()) - before
	t.Logf("requests %v, %d waits, %s", asked, n, time.Since(start))
	if n < len(asked)-1 {
		t.Errorf("%d requests %v and %d waits", len(asked), asked, n)
	}
	if s.hits("/robots.txt") != 1 {
		t.Errorf("robots.txt read %d times", s.hits("/robots.txt"))
	}
}

func TestTheProbeAsksForNoFileRobotsDisallows(t *testing.T) {
	s := newPubSiteIndexed(t, map[string]string{"/robots.txt": "User-agent: *\nDisallow: /.well-known/bonbon.json\n"}, false)
	m := atPub(t, s)
	_, _ = pk(t, m, "S")
	if n := s.hits("/.well-known/bonbon.json"); n != 0 {
		t.Errorf("a disallowed file was asked for %d times", n)
	}
}

// A site that says to stop is asked nothing more by the probe.
func TestAProbeThatIsStoppedAsksNothingMore(t *testing.T) {
	s := newPubSiteIndexed(t, nil, false)
	c := interceptAt(s)
	m := atPub(t, s)
	c.answer("cmarkfind.json", http.StatusTooManyRequests)
	m, _ = pk(t, m, "S")
	if n := s.hits("/.well-known/bonbon.json"); n != 0 || s.hits("/.well-known/cmarkfind.json") != 1 {
		t.Errorf("after a 429: %v (status %q)", s.paths, m.status)
	}
}
