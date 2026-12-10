// Package ui is the cmarkbrowser terminal interface: a scrolling page with
// numbered links, history, and a status line.
package ui

import (
	"context"
	"fmt"
	"github.com/rsdoiel/cmarkbrowser/internal/bookmarks"
	"github.com/rsdoiel/markdownweb/local"
	"github.com/rsdoiel/markdownweb/opensearch"
	"github.com/rsdoiel/markdownweb/page"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"github.com/rsdoiel/cmarkbrowser/internal/bbsync"
	"github.com/rsdoiel/cmarkbrowser/internal/browse"
	"github.com/rsdoiel/cmarkbrowser/internal/render"
	"github.com/rsdoiel/cmarkbrowser/internal/safe"
	"github.com/rsdoiel/cmarkbrowser/internal/search"
	"github.com/rsdoiel/cmarkfind/remote"
	"github.com/rsdoiel/markdownweb/debuglog"
	"github.com/rsdoiel/markdownweb/toc"
)

// maxWidth keeps lines readable on a very wide terminal.
const maxWidth = 100

// fetchTimeout bounds one page load.
const fetchTimeout = 35 * time.Second

// searchTimeout bounds one library or site search: a first search of a
// published index fetches a file a second.
const searchTimeout = 10 * time.Minute

// loadMsg is the result of a page load.
type loadMsg struct {
	v    *browse.View
	err  error
	addr string
	idx  int // history index to move to, or -1 to add a new entry
	took time.Duration
	id   int // the task it answers, 0 for one that cannot be cancelled
}

/** Model is the browser. Create it with New and give it to tea.NewProgram.
 *
 * Keys: Tab and Shift-Tab move the focus between links and Enter follows the
 * focused link; a number then Enter follows that link instead; Esc clears the
 * number, or the focus; b and f go back and forward; q quits; the rest scroll
 * (arrows, PgUp, PgDn, space, g, G).
 *
 * Example:
 *   p := tea.NewProgram(ui.New("https://dave.writersweb.org/", render.Glamour{}))
 */
type Model struct {
	r      render.Renderer
	start  string
	view   *browse.View
	hist   []string
	offs   []int // the scroll position each history entry was left at, in step with hist
	idx    int
	vp     viewport.Model
	w, h   int
	num    string // link number being typed
	focus  int    // number of the focused link, 0 for none
	status string
	busy   bool
	log    *debuglog.Logger // nil unless -debug

	// search: a prompt being typed, and the matches of the last search
	prompt      bool
	query       string // pattern being typed
	last        string // last pattern run, for / then Enter
	pattern     string // pattern of the active search, "" for none
	matches     []search.Match
	cur         int            // index of the current match
	marked      *search.Marked // the page with the matches marked, for the focus in markedFocus
	markedFocus int

	toc   *toc.Finder // the site's table of contents, read when ] or [ needs it
	probe *prober     // which neighbours answer, so ] and [ pass over dead ones

	// the corpus (cmarkbrowser DR-0003): search with S, fill with F
	corpusPath string // "" when search is off (db: off)
	corpusDir  string // its indexes; "" is the folder beside the file
	// corpusPersonal is set when cmarkfind's configuration is the default one.
	corpusPersonal bool
	corpusUA       string         // the User-Agent a fill sends
	fillPause      time.Duration  // between requests of a fill
	published      *remote.Client // reads published indexes, at one pace for the run
	findPrompt     bool           // a query for the library is being typed
	find           string
	libSets        int // sets in the corpus, for the library prompt

	// the search prompt's other targets (DR-0007): the service, the last target used,
	// the origins the reader allowed in this run, and the descriptions fetched
	svcPrompt  bool
	svc        string
	sitePrompt bool
	siteText   string
	siteHeld   bool   // the Library holds this site's set, for the prompt
	ctxOrigin  string // the web site the search targets are about: the page's, kept on a results page
	probes     *probes
	lastTarget string
	// targetAuto: the open prompt was put on the first target by default, so the
	// probe's answer may move it; Tab, typing or closing it ends that.
	targetAuto bool
	allowed    map[string]bool
	descs      *descCache
	ask        askState
	conf       confState
	lib        libSnap
	filling    bool          // a fill is running
	tasks      *tasks        // what is running, which Esc cancels
	notify     func(tea.Msg) // how a job says how far it is; nil says nothing

	// Sync Bookmarks with BonBon: its file, how BonBon is looked for (nil for
	// bbsync.Detect), the sync waiting for an answer, and a status to show once
	// the page it changed is read again
	bonbonPath string
	detect     func() bbsync.State
	bs         *bonbonSync
	after      string

	// the search services the current page offers in its Link headers (DR-0005)
	services []opensearch.Service

	// the menu bar (DR-0006): nil menus means defaultMenus
	menus []menuDef
	menu  menuState

	// the help, About or License view that replaces the page (DR-0006 item 6)
	info infoState

	// an address being typed (o), and the history file (H)
	addrPrompt bool
	addr       string
	histPath   string // "" records nothing

	// bookmarks and local files
	bmPath        string          // the bookmarks file, "" for bookmarks.md
	localStart    bool            // the start argument is a file the person named
	localOK       map[string]bool // file addresses the person opened; a link never adds to it
	restoreAddr   string          // after an edit, the page to put back at restoreOffset
	restoreOffset int
	site          *local.Site            // the site root the person opened a local site at (DR-0001), nil for none
	rooted        map[string]*local.Site // local pages opened inside a site root, each with its own, so their links are paths
	// a path being typed, for Open Local File or Save As; saving is the page to save
	pathKind, pathText, pathHint string
	saving                       *browse.View
	recent                       []bookmarks.Bookmark // Open Recent's places, read as the menu opens
	bmRows                       []menuItem           // the bookmarks as menu rows, likewise
	review                       *bmReview            // an edited copy of the bookmarks, waiting for y or n
	dlg                          dlgState             // the dialog for one bookmark
	wrapped                      string               // a status that is shown whole, on as many lines as it takes
}

/** New returns a browser that opens start when it runs.
 *
 * Parameters:
 *   start (string) — the first page address
 *   r (render.Renderer) — the renderer
 *
 * Returns:
 *   Model — ready for tea.NewProgram
 *
 * Example:
 *   m := ui.New("https://x.org/a.md", render.Glamour{Style: "dark"})
 */
func New(start string, r render.Renderer) Model {
	return Model{tasks: &tasks{}, r: r, start: start, idx: -1, w: 80, h: 24, allowed: map[string]bool{}, descs: newDescCache(), probes: newProbes(), published: newPublished(), localOK: map[string]bool{}, rooted: map[string]*local.Site{}, toc: toc.NewFinder(), probe: newProber(), vp: viewport.New(viewport.WithWidth(80), viewport.WithHeight(22))}
}

/** WithDebug returns the browser with a debug logger: every key, load, status
 * message, focus move, scroll and resize is written to it as a JSON line. A
 * nil logger logs nothing.
 *
 * Parameters:
 *   l (*debuglog.Logger) — where the events go
 *
 * Returns:
 *   Model — the same browser with logging on
 *
 * Example:
 *   m := ui.New(addr, r).WithDebug(debuglog.New(f))
 */
func (m Model) WithDebug(l *debuglog.Logger) Model {
	m.log = l
	return m
}

// width is the column count pages are rendered to.
func (m Model) width() int { return min(max(m.w, 20), maxWidth) }

// Init loads the start page.
func (m Model) Init() tea.Cmd {
	if m.localStart {
		if m.site != nil {
			abs, err := filepath.Abs(m.start)
			if err != nil {
				abs = m.start
			}
			if _, err := m.site.Inside(abs); err == nil {
				m.rooted[local.Address(abs)] = m.site
			}
		}
		return m.loadFile(m.start, -1, "start")
	}
	return m.load(m.start, -1, "start")
}

// load fetches addr; idx is the history index to move to, or -1 to add an
// entry; why says what asked for it (start, link, history, next, prev) for the
// debug log.
func (m Model) load(addr string, idx int, why string) tea.Cmd {
	if addr == welcomeAddr {
		return m.welcomePage(idx)
	}
	if isCorpusAddr(addr) {
		return m.searchPage(addr, idx)
	}
	if isFileAddr(addr) {
		return m.openFileAddr(addr, idx, why)
	}
	r, width, log := m.r, m.width(), m.log
	// A followed link into an HTML site that this site mirrors opens the
	// Markdown copy when it is there, else the link as written (BonBon's rule).
	var finder *toc.Finder
	if why == "link" && m.canLookUpTOC() {
		finder = m.toc
	}
	page := ""
	if m.view != nil {
		page = m.view.Page.URL
	}
	log.Event("load.start", "addr", addr, "idx", idx, "why", why)
	return m.loadTask(func(parent context.Context) tea.Msg {
		t0 := time.Now()
		ctx, cancel := context.WithTimeout(debuglog.WithContext(parent, log), fetchTimeout)
		defer cancel()
		if finder != nil {
			for _, mir := range finder.Mirrors(ctx, page) {
				dest := mir.Translate(addr)
				if dest == "" {
					continue
				}
				if v, err := browse.Open(ctx, dest, r, width); err == nil {
					log.Event("mirror.follow", "link", addr, "mirror", dest, "ok", true)
					return loadMsg{v: v, addr: dest, idx: idx, took: time.Since(t0)}
				}
				log.Event("mirror.follow", "link", addr, "mirror", dest, "ok", false)
			}
		}
		v, err := browse.Open(ctx, addr, r, width)
		return loadMsg{v: v, err: err, addr: addr, idx: idx, took: time.Since(t0)}
	})
}

// Update handles keys, resizes and finished loads, and logs what happened.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	before := m.status
	switch v := msg.(type) {
	case tea.KeyPressMsg:
		m.log.Event("key", "key", v.String(), "num", m.num, "focus", m.focus)
	case tea.WindowSizeMsg:
		m.log.Event("resize", "w", v.Width, "h", v.Height)
	}
	next, cmd := m.update(msg)
	if nm, ok := next.(Model); ok && cmd == nil && nm.menu.up && nm.menuName() == "Search" {
		cmd = nm.probeCmd() // the Library rows need to know what the site offers
	}
	if nm, ok := next.(Model); ok && nm.status != "" && nm.status != before {
		m.log.Event("status", "text", nm.status)
	}
	return next, cmd
}

// update is Update without the logging.
func (m Model) update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		m.vp.SetWidth(m.w)
		m.vp.SetHeight(max(m.h-2, 1))
		if m.info.up {
			m = m.reflowInfo()
		}
		if m.view != nil {
			if err := m.view.Rerender(m.r, m.width()); err != nil {
				m.status = err.Error()
			}
			m.reindex()
			m.refresh()
		}
		return m, nil
	case loadMsg:
		if msg.id != 0 && !m.tasks.finish(msg.id) {
			return m, nil // cancelled
		}
		return m.loaded(msg), nil
	case progressMsg:
		return m.progressed(msg), nil
	case editDoneMsg:
		return m.editDone(msg)
	case bmEditedMsg:
		return m.bookmarksEdited(msg), nil
	case tocMsg:
		if msg.id != 0 && !m.tasks.finish(msg.id) {
			return m, nil
		}
		return m.tocAnswered(msg)
	case fillMsg:
		return m.fillDone(msg), nil
	case bookmarksMsg:
		return m.bookmarksBuilt(msg), nil
	case probeMsg:
		return m.probed(msg), nil
	case libMsg:
		return m.libraryDone(msg), nil
	case refreshCheckMsg:
		return m.refreshChecked(msg)
	case tea.KeyPressMsg:
		return m.key(msg)
	case tea.PasteMsg:
		return m.pasted(msg.Content), nil
	}
	return m, nil
}

// loaded installs a finished load, or shows its error and keeps the old page.
func (m Model) loaded(msg loadMsg) Model {
	m.busy = false
	after := m.after
	m.after = ""
	if msg.err != nil {
		m.restoreAddr = ""
		m.log.Event("load.done", "addr", msg.addr, "ok", false, "err", msg.err, "ms", msg.took)
		m.status = msg.err.Error()
		return m
	}
	m.log.Event("load.done", "addr", msg.addr, "final", msg.v.Page.URL, "ok", true, "idx", msg.idx, "ms", msg.took,
		"links", len(msg.v.Links), "missing_keys", msg.v.Missing)
	m.status = ""
	var told []string
	if len(msg.v.Missing) > 0 {
		told = append(told, "no front matter value for {{page."+strings.Join(msg.v.Missing, "}}, {{page.")+"}}")
	}
	told = append(told, msg.v.Notes...)
	if after != "" {
		told = append([]string{after}, told...)
	}
	m.status = strings.Join(told, "; ")
	// remember where the page being left was scrolled to, for going back to it
	if m.view != nil && m.idx >= 0 && m.idx < len(m.offs) {
		m.offs[m.idx] = m.vp.YOffset()
	}
	m.view = msg.v
	if msg.v.Width != m.width() { // the window changed while the page was on its way
		if err := msg.v.Rerender(m.r, m.width()); err != nil {
			m.status = err.Error()
		}
	}
	if m.sourceOpen() { // another page arrived: this source is no longer its
		m.info = infoState{}
	}
	if !isCorpusAddr(msg.v.Page.URL) { // a results page made here belongs to the site it was made for
		m.services = servicesOf(msg.v.Page)
		m.ctxOrigin = ""
		if offersService(msg.v.Page.URL) {
			m.ctxOrigin = originOf(msg.v.Page.URL)
		}
	}
	addr := msg.v.Page.URL
	if msg.idx < 0 {
		if m.idx+1 < len(m.hist) {
			m.hist = m.hist[:m.idx+1]
		}
		m.offs = append(m.offs[:len(m.hist):len(m.hist)], 0)
		m.hist = append(m.hist, addr)
		m.idx = len(m.hist) - 1
	} else {
		m.idx = msg.idx
	}
	m.focus = 0
	// a search belongs to the page it was run on
	m.prompt, m.query, m.matches, m.marked, m.pattern, m.cur = false, "", nil, nil, "", 0
	m.vp.SetContent(msg.v.Display(0))
	m.vp.GotoTop()
	if msg.idx >= 0 && msg.idx < len(m.offs) {
		m.vp.SetYOffset(m.offs[msg.idx]) // back or forward: where it was left, clamped to the new length
	}
	if m.restoreAddr != "" && m.restoreAddr == msg.v.Page.URL {
		m.vp.SetYOffset(m.restoreOffset) // back where the edit began, clamped to the new length
	}
	m.restoreAddr = ""
	if msg.idx < 0 { // a link to page#heading opens with the heading near the top
		if u, err := url.Parse(msg.addr); err == nil && u.Fragment != "" {
			if line, ok := msg.v.LineOfFragment(u.Fragment); ok {
				m.vp.SetYOffset(line)
			}
		}
	}
	return m.record()
}

// key handles one key press.
func (m Model) key(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if m.menu.up { // over a page, or over its source
		return m.menuKey(msg)
	}
	if m.info.up {
		return m.infoKey(msg)
	}
	if m.conf.up {
		return m.confKey(msg)
	}
	if m.ask.up {
		return m.askKey(msg)
	}
	if m.dlg.up {
		return m.dialogKey(msg)
	}
	if m.svcPrompt {
		return m.svcKey(msg)
	}
	if m.sitePrompt {
		return m.sitePromptKey(msg)
	}
	if m.pathKind != "" {
		return m.pathKey(msg)
	}
	if m.findPrompt {
		return m.findKey(msg)
	}
	if m.addrPrompt {
		return m.addrKey(msg)
	}
	if m.prompt {
		return m.promptKey(msg)
	}
	s := msg.String()
	switch {
	case s == "q" && m.num == "" && m.qGoesBack():
		return m.step(-1)
	case s == "ctrl+c" || (s == "q" && m.num == ""):
		m.log.Event("quit", "key", s)
		return m, tea.Quit
	case len(s) == 1 && s[0] >= '0' && s[0] <= '9':
		if len(m.num) < 4 {
			m.num += s
		}
		m.status = ""
		return m, nil
	case s == "esc":
		// Esc undoes one thing: a typed number, else the focus, else the search.
		switch {
		case m.num != "":
		case m.tasks.any(true):
			return m.stopLoading(), nil
		case m.focus != 0:
			m.setFocus(0)
		case len(m.matches) > 0:
			m.clearSearch()
		default:
			if what, ok := m.tasks.cancelJob(); ok {
				m.toc = toc.NewFinder()
				m.status = "cancelling the " + what + "…"
				return m, nil
			}
		}
		m.num, m.status = "", ""
		return m, nil
	case s == ":" && m.num == "":
		return m.openMenu(0), nil
	case s == "?" && m.num == "":
		return m.openInfo(infoKeys), nil
	case strings.HasPrefix(s, "alt+") && m.num == "":
		if nm, ok := m.altMenu(s); ok {
			return nm, nil
		}
	case s == "S" && m.num == "":
		nm := m.startSearch()
		return nm, nm.probeCmd()
	case s == "F" && m.num == "":
		return m.startFill()
	case s == "m" && m.num == "":
		return m.mark(), nil
	case s == "e" && m.num == "":
		return m.editPage()
	case s == "o" && m.num == "":
		return m.openAddrPrompt(), nil
	case s == "H" && m.num == "":
		return m.openHistory()
	case s == "B" && m.num == "":
		return m.openBookmarks()
	case s == "/" && m.num == "":
		return m.openSearchOn(targetPage, ""), nil
	case s == "n" && m.num == "":
		return m.nextMatch(1), nil
	case s == "N" && m.num == "":
		return m.nextMatch(-1), nil
	case s == "tab":
		return m.moveFocus(1), nil
	case s == "shift+tab":
		return m.moveFocus(-1), nil
	case s == "backspace" && m.num != "":
		m.num = m.num[:len(m.num)-1]
		return m, nil
	case s == "enter" && m.num != "":
		return m.follow()
	case s == "enter" && m.focus != 0:
		m.num = strconv.Itoa(m.focus)
		return m.follow()
	case s == "]" && m.num == "":
		return m.sibling("urlNext", "no next page")
	case s == "[" && m.num == "":
		return m.sibling("urlPrev", "no previous page")
	case s == "b" || s == "left":
		return m.step(-1)
	case s == "f" || s == "right":
		return m.step(1)
	}
	var cmd tea.Cmd
	m.vp, cmd = m.vp.Update(msg)
	m.log.Event("scroll", "key", s, "offset", m.vp.YOffset(), "percent", int(m.vp.ScrollPercent()*100))
	return m, cmd
}

// sibling loads the page named by a front matter key (urlNext or urlPrev) of
// the current page, as a new visit. When the page has no such key, or it is
// not an address, the status says so and the page stays.
func (m Model) sibling(key, none string) (tea.Model, tea.Cmd) {
	m.status = ""
	if m.view == nil || m.busy {
		return m, nil
	}
	dest := ""
	if v, ok := m.view.Page.Meta[key]; ok && v != nil {
		dest = strings.TrimSpace(fmt.Sprint(v))
	}
	if dest == "" {
		// The page names no such page: ask the site's table of contents
		// (antennaApp DR-0013 5), which is read now and not when the page loads.
		if m.canLookUpTOC() {
			dir := -1
			if key == "urlNext" {
				dir = 1
			}
			m.busy, m.status = true, "looking in the table of contents"
			return m, m.lookupTOC(dir)
		}
		m.status = none
		return m, nil
	}
	why := "prev"
	if key == "urlNext" {
		why = "next"
	}
	if m.view.Site != nil {
		pagePath, _ := local.PathOf(m.view.Page.URL)
		ll, err := m.view.Site.ResolveLink(pagePath, dest)
		if err != nil {
			m.status = err.Error()
			return m, nil
		}
		l := browse.Link{URL: ll.URL}
		if ll.Path != "" {
			l = browse.Link{URL: local.Address(ll.Path), Path: ll.Path}
		}
		return m.followResolved(l, why)
	}
	addr, err := browse.Resolve(m.view.Page.URL, dest)
	if err != nil {
		m.status = err.Error()
		return m, nil
	}
	m.busy, m.status = true, "loading "+addr
	return m, m.load(addr, -1, why)
}

// focusable returns the links whose markers were found in the rendered text.
func (m Model) focusable() []browse.Link {
	var out []browse.Link
	if m.view == nil {
		return nil
	}
	for _, l := range m.view.Links {
		if _, ok := m.view.LineOf(l.N); ok {
			out = append(out, l)
		}
	}
	return out
}

// moveFocus moves the focus to the next (dir 1) or previous (dir -1) link. With
// no focus, it starts from the first link in the window going forward, and
// from the last link in the window going back. It stops at either end.
func (m Model) moveFocus(dir int) Model {
	links := m.focusable()
	if len(links) == 0 {
		m.status = "no links on this page"
		return m
	}
	m.status = ""
	at := -1
	for i, l := range links {
		if l.N == m.focus {
			at = i
		}
	}
	top, bottom := m.vp.YOffset(), m.vp.YOffset()+m.vp.Height()
	switch {
	case at < 0 && dir > 0:
		at = 0
		for i, l := range links {
			if line, _ := m.view.LineOf(l.N); line >= top {
				at = i
				break
			}
		}
	case at < 0:
		at = len(links) - 1
		for i := len(links) - 1; i >= 0; i-- {
			if line, _ := m.view.LineOf(links[i].N); line < bottom {
				at = i
				break
			}
		}
	case at+dir < 0:
		m.status = "first link"
		return m
	case at+dir >= len(links):
		m.status = "last link"
		return m
	default:
		at += dir
	}
	m.setFocus(links[at].N)
	return m
}

// setFocus focuses link n (0 for none), redraws, and scrolls it into view.
func (m *Model) setFocus(n int) {
	m.focus = n
	url := ""
	for _, l := range m.view.Links {
		if l.N == n {
			url = l.URL
		}
	}
	m.log.Event("focus", "n", n, "url", url)
	m.refresh()
	if n == 0 {
		return
	}
	line, ok := m.view.LineOf(n)
	if !ok {
		return
	}
	if top, h := m.vp.YOffset(), m.vp.Height(); line < top || line >= top+h {
		m.vp.SetYOffset(max(line-h/3, 0))
	}
}

// follow opens the link whose number has been typed.
func (m Model) follow() (tea.Model, tea.Cmd) {
	n, _ := strconv.Atoi(m.num)
	m.num = ""
	if m.view != nil {
		for _, l := range m.view.Links {
			if l.N == n {
				return m.followLink(l)
			}
		}
	}
	m.status = fmt.Sprintf("no link %d", n)
	return m, nil
}

// step moves through history by delta, doing nothing at either end.
func (m Model) step(delta int) (tea.Model, tea.Cmd) {
	to := m.idx + delta
	if to < 0 || to >= len(m.hist) {
		return m, nil
	}
	m.busy, m.status = true, "loading "+m.hist[to]
	return m, m.load(m.hist[to], to, "history")
}

// View draws the title line, the page and the status line.
func (m Model) View() tea.View {
	title := "cmarkbrowser"
	if m.view != nil {
		title = m.view.Page.Title()
		if title == "" {
			title = shown(m.view.Page.URL)
		}
		if !m.isWelcome() { // its address says nothing to a reader
			title += "  " + shown(m.view.Page.URL)
		}
		if m.view.Page.Reader {
			title += "  [HTML, reader view]"
		}
		switch m.view.Page.Kind {
		case page.KindXML, page.KindText:
			title += "  [source]"
		case page.KindImage:
			title += "  [image, not shown]"
		case page.KindFile:
			title += "  [file, not downloaded]"
		}
	}
	foot := m.footerLeft()
	if m.view != nil {
		foot += fmt.Sprintf("  %3.0f%%", m.vp.ScrollPercent()*100)
	}
	if len(m.matches) > 0 {
		foot += fmt.Sprintf("  /%s  %d of %d  n next  N prev  Esc clear", m.pattern, m.cur+1, len(m.matches))
	}
	if m.focus != 0 && m.view != nil {
		for _, l := range m.view.Links {
			if l.N == m.focus {
				foot = m.footerLeft() + "  → " + shown(l.URL)
			}
		}
	}
	switch {
	case m.conf.up:
		foot = m.conf.text
	case m.ask.up:
		foot = "search is on " + m.ask.host + "; send queries there? (y/n)"
	case m.findPrompt, m.prompt, m.svcPrompt, m.sitePrompt:
		foot = m.searchFooter()
	case m.addrPrompt:
		foot = "open: " + m.addr + "▏"
	case m.pathKind != "":
		foot = m.pathFooter()
	case m.info.up && m.bs != nil:
		foot = m.bs.question
	case m.info.up && m.review != nil:
		foot = m.review.question
	case m.status != "":
		foot = m.status
	case m.menu.up:
		foot = m.menuFooter()
	case m.dlg.up:
		foot = "Tab next field  Enter save  Esc cancel"
	case m.sourceOpen():
		foot = "q or Esc close  Up/Down scroll  : menu"
	case m.info.up:
		foot = "q or Esc close  Up/Down scroll"
	case m.num != "":
		foot = "link " + m.num + "  (Enter to follow, Esc to cancel)"
	}
	body := m.vp.View()
	if m.info.up {
		title, body = m.info.title, m.info.vp.View()
	}
	if m.dlg.up {
		body = overlay(body, m.dialogBox(), m.w)
	}
	if m.menu.up {
		title = m.barLine()
		body = overlay(body, m.dropdown(m.w), m.w)
	}
	if m.status != "" && foot == m.status && (m.tasks.any(true) || m.tasks.any(false)) && !strings.HasPrefix(foot, "cancel") && !m.menu.up && !m.info.up {
		foot += "  Esc cancels"
	}
	// the footer can quote a page, a server or a file: nothing in it, or in the
	// title, may steer the terminal
	title, foot = safe.Line(title), safe.Line(foot)
	footLines := []string{clip(foot, m.w)}
	long := m.conf.up || m.ask.up || m.info.up && (m.bs != nil || m.review != nil) || m.status != "" && m.status == m.wrapped
	if long && len([]rune(foot)) > m.w {
		// a question too long for one line takes the lines above the footer, so its (y/n) is seen
		footLines = wrapWords(foot, m.w)
		bl := strings.Split(body, "\n")
		for k := 0; k < len(footLines)-1; k++ {
			if at := len(bl) - (len(footLines) - 1) + k; at >= 0 {
				bl[at] = footLines[k]
			}
		}
		body = strings.Join(bl, "\n")
	}
	v := tea.NewView(clip(title, m.w) + "\n" + body + "\n" + footLines[len(footLines)-1])
	v.AltScreen = true
	return v
}

// wrapWords breaks s at spaces into lines of at most w runes.
func wrapWords(s string, w int) []string {
	if w <= 0 {
		return []string{s}
	}
	var lines []string
	cur := ""
	for _, word := range strings.Fields(s) {
		// a word longer than a line, such as a path, is cut across lines
		for r := []rune(word); len(r) > w; r = []rune(word) {
			if cur != "" {
				lines = append(lines, cur)
				cur = ""
			}
			lines, word = append(lines, string(r[:w])), string(r[w:])
		}
		switch {
		case cur == "":
			cur = word
		case len([]rune(cur))+1+len([]rune(word)) <= w:
			cur += " " + word
		default:
			lines = append(lines, cur)
			cur = word
		}
	}
	return append(lines, clip(cur, w))
}

// clip cuts s to at most w runes, so a long address cannot wrap the status lines.
func clip(s string, w int) string {
	if w <= 0 {
		return s
	}
	if r := []rune(s); len(r) > w {
		return strings.TrimSpace(string(r[:w-1])) + "…"
	}
	return s
}
