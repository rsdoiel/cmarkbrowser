package ui

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/rsdoiel/cmarkbrowser"
	"github.com/rsdoiel/cmarkbrowser/internal/browse"
	"github.com/rsdoiel/cmarkbrowser/internal/results"
	"github.com/rsdoiel/cmarkfind/corpus"
	"github.com/rsdoiel/cmarkfind/index"
	"github.com/rsdoiel/cmarkfind/remote"
	"github.com/rsdoiel/markdownweb/debuglog"
	"github.com/rsdoiel/markdownweb/fetch"
	"github.com/rsdoiel/markdownweb/opensearch"
)

// The probe of cmarkbrowser DR-0007 item 5: what a site offers, learned once for
// each origin in a run, the first time the reader presses S on it, never when a
// page loads. Its answer says whether the site publishes an index (Site and
// Library can search it) and what search services its files name.

// probeResult is what the probe learned about one origin.
type probeResult struct {
	found    *remote.Found        // the published index, nil when there is none
	indexErr error                // why the index could not be looked for, other than there being none
	services []opensearch.Service // the services the site's files name
	svcErr   error

	kept keptIndex // the published index, opened at the first search
}

// use gives the published index to one search; see keptIndex.use.
func (r *probeResult) use(ctx context.Context, run *remote.Client) (*index.Index, func(), error) {
	if r.found == nil {
		return nil, func() {}, remote.ErrNoIndex
	}
	return r.kept.use(ctx, run, r.found.Manifest)
}

// probeFetch are the options for what a site's files say about its search
// services; its published index is read with publishedOptions.
func probeFetch() fetch.Options {
	return fetch.Options{UserAgent: "cmarkbrowser/" + cmarkbrowser.Version}
}

// probes keeps the probe of every origin of this run.
type probes struct {
	mu      sync.Mutex
	done    map[string]*probeResult
	running map[string]bool
}

func newProbes() *probes {
	return &probes{done: map[string]*probeResult{}, running: map[string]bool{}}
}

func (p *probes) result(origin string) *probeResult {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.done[origin]
}

func (p *probes) isRunning(origin string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.running[origin]
}

// start marks origin as being probed; false when it already is or has been.
func (p *probes) start(origin string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.running[origin] || p.done[origin] != nil {
		return false
	}
	p.running[origin] = true
	return true
}

func (p *probes) finish(origin string, r *probeResult) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.running, origin)
	p.done[origin] = r
}

// probeMsg says a probe has finished.
type probeMsg struct{ origin string }

// pageOrigin is the origin of the web site the search targets are about: the web
// page being read, or the page a results page was made from; "" for anything else.
func (m Model) pageOrigin() string {
	if m.view == nil {
		return ""
	}
	return m.ctxOrigin
}

// siteKey is the name a set of this site has: the address of its outline.
func siteSetName(origin string) string { return origin + "/.well-known/toc.opml" }

// probeResult is the answer for the page's origin, nil before the probe is done.
func (m Model) siteProbe() *probeResult {
	if o := m.pageOrigin(); o != "" {
		return m.probes.result(o)
	}
	return nil
}

// checking reports whether the page's origin is being probed.
func (m Model) checking() bool {
	o := m.pageOrigin()
	return o != "" && m.probes.isRunning(o)
}

// probeCmd starts the probe of the page's origin when it has not been made.
func (m Model) probeCmd() tea.Cmd {
	origin := m.pageOrigin()
	if origin == "" || !m.probes.start(origin) {
		return nil
	}
	ps, site, pub := m.probes, origin+"/", m.published
	log := m.log
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(debuglog.WithContext(context.Background(), log), fetchTimeout)
		defer cancel()
		res := &probeResult{}
		found, err := pub.Run().Discover(ctx, origin+"/")
		switch {
		case err == nil:
			res.found = found
		case errors.Is(err, remote.ErrNoIndex):
		default:
			res.indexErr = err
		}
		res.services, res.svcErr = opensearch.Discover(ctx, fetch.New(probeFetch()), site, nil, opensearch.Policy{Origin: origin, AnyOrigin: true})
		log.Event("probe", "origin", origin, "index", res.found != nil, "services", len(res.services), "index_err", res.indexErr, "service_err", res.svcErr)
		ps.finish(origin, res)
		return probeMsg{origin}
	}
}

// probed says why a probe found trouble, on the status line, when the reader is
// still on that site. A site that publishes nothing is no trouble.
func (m Model) probed(msg probeMsg) Model {
	if m.pageOrigin() != msg.origin {
		return m
	}
	r := m.probes.result(msg.origin)
	if r == nil {
		return m
	}
	if m.targetAuto && m.searchTarget() != "" && m.searchText() == "" {
		if t := m.firstTarget(); t != m.searchTarget() {
			m = m.openSearchOn(t, "")
			m.targetAuto = false
		}
	}
	host := hostOf(msg.origin)
	for _, err := range []error{r.indexErr, r.svcErr} {
		switch {
		case err == nil:
		case errors.Is(err, fetch.ErrUnavailable):
			m.status = host + " unreachable"
			return m
		default:
			m.status = firstLine(err.Error())
			return m
		}
	}
	return m
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

// allServices are the services this page's site offers: the page's own Link
// headers first, then those the site's files name.
func (m Model) allServices() []opensearch.Service {
	out := append([]opensearch.Service(nil), m.services...)
	r := m.siteProbe()
	if r == nil {
		return out
	}
	seen := map[string]bool{}
	for _, s := range out {
		seen[serviceKey(s)] = true
	}
	for _, s := range r.services {
		if !seen[serviceKey(s)] {
			seen[serviceKey(s)] = true
			out = append(out, s)
		}
	}
	return out
}

func serviceKey(s opensearch.Service) string {
	if s.Description != "" {
		return s.Description
	}
	return s.Url.Template
}

// serviceHost is where a service's queries go: the host of its description, or
// of its search template when it has none.
func serviceHost(s opensearch.Service) string {
	if s.Description != "" {
		return hostOf(s.Description)
	}
	return hostOf(s.Url.Template)
}

func serviceOrigin(s opensearch.Service) string {
	if s.Description != "" {
		return originOf(s.Description)
	}
	return s.Url.Origin()
}

// libraryHolds reports whether the corpus holds a set called name.
func (m Model) libraryHolds(name string) bool {
	if !m.libraryAvailable() {
		return false
	}
	db, err := corpus.Open(m.corpusPath)
	if err != nil {
		return false
	}
	defer db.Close()
	sets, err := db.Sets(context.Background())
	if err != nil {
		return false
	}
	for _, s := range sets {
		if s.Name == name {
			return true
		}
	}
	return false
}

// siteSearchable reports whether the Site target can be searched: the site
// publishes an index, or the Library holds a set for it.
func (m Model) siteSearchable() bool {
	o := m.pageOrigin()
	if o == "" {
		return false
	}
	if r := m.probes.result(o); r != nil && r.found != nil {
		return true
	}
	return m.libraryHolds(siteSetName(o))
}

// siteIndexKnown reports whether the probe found a published index for the page's site.
func (m Model) siteIndexKnown() bool {
	r := m.siteProbe()
	return r != nil && r.found != nil
}

// addresses of the results pages made here. They have no entry in history and
// are made again when the reader returns to them.
const (
	siteScheme = "index:site?"
	libScheme  = "index:search?"
)

func searchAddr(scheme, q, origin string) string {
	v := url.Values{"q": {q}}
	if origin != "" {
		v.Set("o", origin)
	}
	return scheme + v.Encode()
}

// searchPage makes the command that runs the search an address names (a library
// or site search) and shows the results as a page. Going back to a results page
// runs it again.
func (m Model) searchPage(addr string, idx int) tea.Cmd {
	r, width, log, path, ps, pub := m.r, m.width(), m.log, m.corpusPath, m.probes, m.published
	log.Event("load.start", "addr", addr, "idx", idx, "why", "search")
	return func() tea.Msg {
		t0 := time.Now()
		fail := func(err error) tea.Msg { return loadMsg{err: err, addr: addr, idx: idx, took: time.Since(t0)} }
		site := strings.HasPrefix(addr, siteScheme)
		rest := strings.TrimPrefix(strings.TrimPrefix(addr, siteScheme), libScheme)
		vals, err := url.ParseQuery(rest)
		if err != nil || (!site && !strings.HasPrefix(addr, libScheme) && !strings.HasPrefix(addr, corpusScheme)) {
			return fail(fmt.Errorf("not a search address: %s", addr))
		}
		if strings.HasPrefix(addr, corpusScheme) && !strings.HasPrefix(addr, libScheme) {
			vals, err = url.ParseQuery(strings.TrimPrefix(addr, corpusScheme[:len("index:search?")]))
		}
		q, origin := vals.Get("q"), vals.Get("o")
		ctx, cancel := context.WithTimeout(debuglog.WithContext(context.Background(), log), searchTimeout)
		defer cancel()
		have := path != "" && fileExists(path)
		var pr *probeResult
		if origin != "" {
			pr = ps.result(origin)
		}
		key := siteSetName(origin)
		run := pub.Run() // one for this search, its references included
		done := func() {}
		defer func() { done() }()
		// the site's published index is opened only when a search needs it: not when the
		// Library already holds a set of that name, which is searched instead
		var ix *index.Index
		var ixErr error
		opened := false
		getIx := func() (*index.Index, error) {
			if !opened {
				opened = true
				if pr == nil || pr.found == nil {
					ixErr = remote.ErrNoIndex
				} else if ix, done, ixErr = pr.use(ctx, run); ixErr != nil {
					log.Event("search.index", "origin", origin, "err", ixErr)
				}
			}
			return ix, ixErr
		}
		var res *corpus.Results
		switch {
		case site:
			res, err = siteResults(ctx, run, path, have, key, getIx, q)
		case have:
			res, err = libraryResults(ctx, run, path, key, origin != "", getIx, q)
		case origin != "":
			sx, ierr := getIx()
			if ierr != nil {
				return fail(fmt.Errorf("%s: %v", hostOf(origin), ierr))
			}
			res, err = corpus.SearchIndex(ctx, sx, key, q, corpus.SearchOptions{Limit: maxHits})
		default:
			return fail(fmt.Errorf("no index sets at %s", path))
		}
		if err != nil {
			return fail(err)
		}
		v, err := browse.OpenMarkdown(ctx, addr, results.Page(q, res), r, width)
		return loadMsg{v: v, err: err, addr: addr, idx: idx, took: time.Since(t0)}
	}
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }

// heldSet reports whether the corpus holds a set called name.
func heldSet(ctx context.Context, db *corpus.DB, name string) bool {
	sets, err := db.Sets(ctx)
	if err != nil {
		return false
	}
	for _, s := range sets {
		if s.Name == name {
			return true
		}
	}
	return false
}

// libraryResults searches every stored set, and the site's published index too
// when it has one and the Library does not hold it already.
func libraryResults(ctx context.Context, run *remote.Client, path, key string, site bool, getIx func() (*index.Index, error), q string) (*corpus.Results, error) {
	db, err := corpus.Open(path)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	db.SetClient(run)
	opts := corpus.SearchOptions{Limit: maxHits}
	if site && !heldSet(ctx, db, key) {
		if ix, err := getIx(); err == nil {
			opts.Extra = []corpus.ExtraSet{{Name: key, Index: ix}}
		} // a Library search goes on without the site's index when it cannot be opened
	}
	return db.SearchWith(ctx, q, opts)
}

// siteResults searches one site's index: the Library's set when it holds one
// (nothing is fetched), else the published index, with the corpus when there is
// one and by itself when there is not.
func siteResults(ctx context.Context, run *remote.Client, path string, have bool, key string, getIx func() (*index.Index, error), q string) (*corpus.Results, error) {
	if have {
		db, err := corpus.Open(path)
		if err != nil {
			return nil, err
		}
		defer db.Close()
		db.SetClient(run)
		if heldSet(ctx, db, key) {
			return db.SearchWith(ctx, q, corpus.SearchOptions{Limit: maxHits, Set: key})
		}
		ix, err := getIx()
		if err != nil {
			return nil, fmt.Errorf("this site publishes no index to search: %v", err)
		}
		return db.SearchWith(ctx, q, corpus.SearchOptions{Limit: maxHits, Set: key, Extra: []corpus.ExtraSet{{Name: key, Index: ix}}})
	}
	ix, err := getIx()
	if err != nil {
		return nil, fmt.Errorf("this site publishes no index to search: %v", err)
	}
	return corpus.SearchIndex(ctx, ix, key, q, corpus.SearchOptions{Limit: maxHits})
}
