package ui

import (
	"context"
	"errors"
	"fmt"
	"github.com/rsdoiel/cmarkbrowser/internal/browse"
	"github.com/rsdoiel/markdownweb/debuglog"
	"net/url"
	"os"
	"strings"
	"sync"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/rsdoiel/cmarkbrowser"
	"github.com/rsdoiel/cmarkfind/corpus"
	"github.com/rsdoiel/markdownweb/fetch"
	"github.com/rsdoiel/markdownweb/opensearch"
)

// The search targets of cmarkbrowser DR-0007. S swaps the footer for a prompt;
// Tab cycles the available targets; Enter runs the query on the active one and
// Esc abandons it. Page is the find-in-page of /, Library the corpus search of
// DR-0003, Service the search service a page offers. (Site comes with the probe.)
const (
	targetPage    = "page"
	targetSite    = "site"
	targetLibrary = "library"
	targetService = "service"
)

// targetOrder is the order Tab cycles in.
var targetOrder = []string{targetPage, targetSite, targetLibrary, targetService}

// descCache keeps the descriptions fetched in this run, by address, so a second
// search of the same service does not fetch it again. Only a good description is kept.
type descCache struct {
	mu sync.Mutex
	m  map[string]*opensearch.Description
}

func newDescCache() *descCache { return &descCache{m: map[string]*opensearch.Description{}} }

func (c *descCache) get(addr string) (*opensearch.Description, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	d, ok := c.m[addr]
	return d, ok
}

func (c *descCache) put(addr string, d *opensearch.Description) {
	c.mu.Lock()
	c.m[addr] = d
	c.mu.Unlock()
}

// askState is the one-line question put before a query goes to a service on
// another origin than the page's (DR-0005 item 5): nothing is sent before y.
type askState struct {
	up     bool
	query  string
	origin string
	host   string
}

// searchTarget is the target of the open search prompt: "page", "library" or
// "service", "" when none is open.
func (m Model) searchTarget() string {
	switch {
	case m.prompt:
		return targetPage
	case m.findPrompt:
		return targetLibrary
	case m.svcPrompt:
		return targetService
	case m.sitePrompt:
		return targetSite
	}
	return ""
}

// libraryAvailable reports whether there is a corpus to search: one is
// configured and its file exists.
func (m Model) libraryAvailable() bool {
	if m.corpusPath == "" {
		return false
	}
	_, err := os.Stat(m.corpusPath)
	return err == nil
}

// targetAvailable reports whether a target can be searched now. Page always
// can when a page is loaded; Service when the page offers one; Library when a
// corpus exists; Site waits for the probe.
func (m Model) targetAvailable(t string) bool {
	switch t {
	case targetPage:
		return m.view != nil
	case targetSite:
		return m.siteSearchable()
	case targetLibrary:
		return m.libraryAvailable() || m.siteIndexKnown()
	case targetService:
		return len(m.allServices()) > 0
	}
	return false
}

// firstTarget is where S opens the first time: Site, else Library, else Page,
// never Service, the one target that sends the words away.
func (m Model) firstTarget() string {
	for _, t := range []string{targetSite, targetLibrary} {
		if m.targetAvailable(t) {
			return t
		}
	}
	return targetPage
}

// searchText is what has been typed in the open prompt.
func (m Model) searchText() string {
	switch {
	case m.prompt:
		return m.query
	case m.findPrompt:
		return m.find
	case m.svcPrompt:
		return m.svc
	case m.sitePrompt:
		return m.siteText
	}
	return ""
}

// closeSearch closes every search prompt and forgets what was typed.
func (m Model) closeSearch() Model {
	m.prompt, m.query = false, ""
	m.findPrompt, m.find = false, ""
	m.svcPrompt, m.svc = false, ""
	m.sitePrompt, m.siteText = false, ""
	return m
}

// openSearchOn opens the prompt of target t with text already in it.
func (m Model) openSearchOn(t, text string) Model {
	m = m.closeSearch()
	m.status = ""
	switch t {
	case targetPage:
		if m.view == nil {
			m.status = "no page to search"
			return m
		}
		m.prompt, m.query = true, text
	case targetLibrary:
		m.findPrompt, m.find = true, text
		m.libSets = m.librarySets()
	case targetService:
		m.svcPrompt, m.svc = true, text
	case targetSite:
		m.sitePrompt, m.siteText = true, text
		m.siteHeld = m.libraryHolds(siteSetName(m.pageOrigin()))
	}
	return m
}

// startSearch is S: the prompt opens on the target used last, else the first.
func (m Model) startSearch() Model {
	t := m.lastTarget
	m.targetAuto = false
	if t == "" || !m.targetAvailable(t) {
		t = m.firstTarget()
		// The probe may not have answered: the prompt then follows its answer
		// until the reader chooses a target or types.
		m.targetAuto = m.lastTarget == ""
	}
	return m.openSearchOn(t, "")
}

// cycleTarget moves the open prompt to the next (1) or previous (-1) available
// target, keeping what was typed.
func (m Model) cycleTarget(dir int) Model {
	cur := m.searchTarget()
	text := m.searchText()
	m.targetAuto = false
	at := 0
	for i, t := range targetOrder {
		if t == cur {
			at = i
		}
	}
	for n := 1; n <= len(targetOrder); n++ {
		t := targetOrder[((at+dir*n)%len(targetOrder)+len(targetOrder))%len(targetOrder)]
		if m.targetAvailable(t) {
			return m.openSearchOn(t, text)
		}
	}
	return m
}

// librarySets is how many sets the corpus holds, for the prompt.
func (m Model) librarySets() int {
	if !m.libraryAvailable() {
		if m.siteIndexKnown() {
			return 1
		}
		return 0
	}
	db, err := corpus.OpenConfig(m.index())
	if err != nil {
		return 0
	}
	defer db.Close()
	sets, err := db.Sets(context.Background())
	if err != nil {
		return 0
	}
	n := len(sets)
	if m.siteIndexKnown() {
		held := false
		for _, s := range sets {
			held = held || s.Name == siteSetName(m.pageOrigin())
		}
		if !held {
			n++ // the site's published index, searched with them
		}
	}
	return n
}

// searchFooter is the prompt shown in place of the footer.
func (m Model) searchFooter() string {
	switch {
	case m.prompt:
		return "search page: " + m.query + "▏" + m.checkingNote()
	case m.findPrompt:
		return fmt.Sprintf("search all index sets (%d %s): %s▏", m.libSets, plural(m.libSets, "index set", "index sets"), m.find) + m.checkingNote()
	case m.svcPrompt:
		return "search service (" + m.serviceLabel() + "): " + m.svc + "▏" + m.checkingNote()
	case m.sitePrompt:
		if m.siteHeld {
			return "search index set (" + hostOf(m.pageOrigin()) + "): " + m.siteText + "▏"
		}
		return "search index set (" + hostOf(m.pageOrigin()) + ", fetched as needed): " + m.siteText + "▏"
	}
	return ""
}

// serviceLabel names the first service for the prompt: its title and host,
// the host alone when it has no title.
func (m Model) serviceLabel() string {
	all := m.allServices()
	if len(all) == 0 {
		return ""
	}
	s := all[0]
	host := serviceHost(s)
	if t := strings.TrimSpace(s.Title); t != "" {
		return t + ", " + host
	}
	return host
}

func hostOf(addr string) string {
	if u, err := url.Parse(addr); err == nil {
		return u.Host
	}
	return addr
}

func originOf(addr string) string {
	if u, err := url.Parse(addr); err == nil {
		return u.Scheme + "://" + u.Host
	}
	return addr
}

// svcKey handles a key while a query for the service is being typed.
func (m Model) svcKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	s := msg.String()
	switch {
	case s == "ctrl+c":
		m.log.Event("quit", "key", s)
		return m, tea.Quit
	case s == "esc":
		m = m.closeSearch()
		m.status = ""
	case s == "tab":
		return m.cycleTarget(1), nil
	case s == "shift+tab":
		return m.cycleTarget(-1), nil
	case s == "enter":
		return m.runService(strings.TrimSpace(m.svc))
	case s == "backspace":
		if m.svc == "" {
			m.svcPrompt = false
			return m, nil
		}
		_, size := utf8.DecodeLastRuneInString(m.svc)
		m.svc = m.svc[:len(m.svc)-size]
	case s == "ctrl+u":
		m.svc = ""
	case msg.Text != "":
		m.svc += msg.Text
	}
	return m, nil
}

// runService sends the query to the page's service, asking first when the
// service is on another origin that has not been allowed in this run.
func (m Model) runService(q string) (tea.Model, tea.Cmd) {
	m = m.closeSearch()
	all := m.allServices()
	if q == "" || len(all) == 0 || m.view == nil {
		return m, nil
	}
	m.lastTarget = targetService
	sv := all[0]
	if sv.CrossOrigin && !m.allowed[serviceOrigin(sv)] {
		m.ask = askState{up: true, query: q, origin: serviceOrigin(sv), host: serviceHost(sv)}
		return m, nil
	}
	return m.sendService(q, sv)
}

func (m Model) sendService(q string, sv opensearch.Service) (tea.Model, tea.Cmd) {
	m.log.Event("search.service", "service", sv.Description, "cross", sv.CrossOrigin)
	m.busy, m.status = true, "searching"
	return m, m.serviceCmd(q, sv)
}

// askKey handles a key while the question about another origin is on the
// footer: y allows the origin for the rest of the run and sends the query; n
// or Esc sends nothing.
func (m Model) askKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch s := msg.String(); s {
	case "ctrl+c":
		m.log.Event("quit", "key", s)
		return m, tea.Quit
	case "y", "Y":
		a := m.ask
		m.ask = askState{}
		m.allowed[a.origin] = true
		all := m.allServices()
		if len(all) == 0 {
			return m, nil
		}
		return m.sendService(a.query, all[0])
	case "n", "N", "esc":
		a := m.ask
		m.ask = askState{}
		m.status = "search service is on another site (" + a.host + "); not used"
	}
	return m, nil
}

// serviceCmd fetches the service's description (once for each address in a run),
// expands its text/markdown template with the query, and loads the result as an
// ordinary page, so it has numbered links and an entry in history.
func (m Model) serviceCmd(q string, sv opensearch.Service) tea.Cmd {
	descs, log := m.descs, m.log
	pageOrigin := m.pageOrigin()
	anyOrigin := sv.CrossOrigin
	r, width := m.r, m.width()
	// the page is loaded under this search's context, so one Esc stops both
	loadAddr := func(parent context.Context, addr string) tea.Msg {
		ctx, cancel := context.WithTimeout(debuglog.WithContext(parent, log), fetchTimeout)
		defer cancel()
		v, err := browse.Open(ctx, addr, r, width)
		return loadMsg{v: v, err: err, addr: addr, idx: -1}
	}
	host := serviceHost(sv)
	return m.loadTask(func(parent context.Context) tea.Msg {
		fail := func(err error) tea.Msg { return loadMsg{err: err, addr: sv.Description, idx: -1} }
		if sv.Description == "" { // bonbon.json's urlSearch: a template, with no description to fetch
			addr, err := sv.Url.Expand(q, 0, 0)
			if err != nil {
				return fail(fmt.Errorf("search service %s: %v", host, err))
			}
			return loadAddr(parent, addr)
		}
		d, ok := descs.get(sv.Description)
		if !ok {
			ctx, cancel := context.WithTimeout(parent, fetchTimeout)
			defer cancel()
			f := fetch.New(fetch.Options{UserAgent: "cmarkbrowser/" + cmarkbrowser.Version, SameOrigin: !anyOrigin})
			var err error
			d, err = opensearch.Fetch(ctx, f, sv.Description, opensearch.Policy{Origin: pageOrigin, AnyOrigin: anyOrigin})
			if err != nil {
				log.Event("search.description", "addr", sv.Description, "err", err)
				switch {
				case errors.Is(err, opensearch.ErrCrossOrigin):
					return fail(fmt.Errorf("search service is on another site (%s); not used", host))
				case errors.Is(err, opensearch.ErrNoSearch):
					return fail(fmt.Errorf("no usable search at %s (its search addresses are on another site, or missing)", host))
				}
				return fail(fmt.Errorf("search service %s: %v", host, err))
			}
			descs.put(sv.Description, d)
		}
		u, ok := d.Url("text/markdown")
		if !ok {
			return fail(fmt.Errorf("no Markdown search at %s", host))
		}
		addr, err := u.Expand(q, 0, 0)
		if err != nil {
			return fail(fmt.Errorf("search service %s: %v", host, err))
		}
		return loadAddr(parent, addr)
	})
}

// checkingNote says on the prompt that the site is still being asked what it offers.
func (m Model) checkingNote() string {
	if m.checking() {
		return "   (checking this site…)"
	}
	return ""
}

// sitePromptKey handles a key while a query for the site's index is being typed.
func (m Model) sitePromptKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	s := msg.String()
	switch {
	case s == "ctrl+c":
		m.log.Event("quit", "key", s)
		return m, tea.Quit
	case s == "esc":
		m = m.closeSearch()
		m.status = ""
	case s == "tab":
		return m.cycleTarget(1), nil
	case s == "shift+tab":
		return m.cycleTarget(-1), nil
	case s == "enter":
		return m.runSite(strings.TrimSpace(m.siteText))
	case s == "backspace":
		if m.siteText == "" {
			m.sitePrompt = false
			return m, nil
		}
		_, size := utf8.DecodeLastRuneInString(m.siteText)
		m.siteText = m.siteText[:len(m.siteText)-size]
	case s == "ctrl+u":
		m.siteText = ""
	case msg.Text != "":
		m.siteText += msg.Text
	}
	return m, nil
}

// runSite searches the site's index; the results are a page made here.
func (m Model) runSite(q string) (tea.Model, tea.Cmd) {
	origin := m.pageOrigin()
	m = m.closeSearch()
	if q == "" || origin == "" {
		return m, nil
	}
	m.lastTarget = targetSite
	m.busy, m.status = true, "searching"
	return m, m.load(searchAddr(siteScheme, q, origin), -1, "search")
}
