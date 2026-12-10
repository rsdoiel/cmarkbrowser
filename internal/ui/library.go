package ui

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/rsdoiel/cmarkfind/corpus"
	"github.com/rsdoiel/cmarkfind/index"
	"github.com/rsdoiel/cmarkfind/remote"
	"github.com/rsdoiel/markdownweb/debuglog"
	"github.com/rsdoiel/markdownweb/fetch"
)

// The Library's upkeep (cmarkbrowser DR-0007 item 7): download a site's
// published index, keep only its manifest as a reference, refresh what is held,
// remove it, and list it. Every download is confirmed with its size first; the
// corpus is cmarkfind's own file, written with cmarkfind's own calls, so a
// library built here is the one `cmarkfind` and `cmarkfind server` use.

const (
	sourceLocal     = "local"
	sourceMirror    = "mirror"
	sourceReference = "reference"
)

// libSnap is what the Library holds, read when a menu opens so that a row can
// say why it does not apply without reading the corpus on every draw.
type libSnap struct {
	sets map[string]string // set name to its source: local, mirror or reference
}

func (s libSnap) source(name string) string { return s.sets[name] }

// refreshable counts the sets that a refresh can act on: downloaded and referenced ones.
func (s libSnap) refreshable() []string {
	var out []string
	for n, src := range s.sets {
		if src == sourceMirror || src == sourceReference {
			out = append(out, n)
		}
	}
	return out
}

// snapLibrary reads the sets of the corpus, if there is one.
func (m Model) snapLibrary() libSnap {
	snap := libSnap{sets: map[string]string{}}
	if !m.libraryAvailable() {
		return snap
	}
	db, err := corpus.OpenConfig(m.index())
	if err != nil {
		return snap
	}
	defer db.Close()
	sets, err := db.Sets(context.Background())
	if err != nil {
		return snap
	}
	for _, s := range sets {
		snap.sets[s.Name] = s.Source
	}
	return snap
}

// ---- why a row does not apply ----

func (m Model) noCorpus() string {
	if m.corpusPath == "" {
		return "no index sets"
	}
	return ""
}

// siteIndexReason is why Download and Add as Reference do not apply: the site
// has to publish an index, and the Library must not hold the site already.
func (m Model) siteIndexReason() string {
	if r := m.noCorpus(); r != "" {
		return r
	}
	o := m.pageOrigin()
	if o == "" {
		return "no site"
	}
	if m.checking() || m.siteProbe() == nil {
		return "checking…"
	}
	if !m.siteIndexKnown() {
		return "this site publishes no index"
	}
	if src := m.lib.source(siteSetName(o)); src != "" {
		return "this index set is already here"
	}
	return ""
}

func (m Model) removeReason() string {
	if r := m.noCorpus(); r != "" {
		return r
	}
	o := m.pageOrigin()
	switch src := m.lib.source(siteSetName(o)); {
	case o == "" || src == "":
		return "this index set is not here"
	case src == sourceLocal:
		return "this index set was built here (use cmarkfind indexer delete)"
	}
	return ""
}

func (m Model) refreshSiteReason() string {
	if r := m.noCorpus(); r != "" {
		return r
	}
	o := m.pageOrigin()
	switch src := m.lib.source(siteSetName(o)); {
	case o == "" || src == "":
		return "this index set is not here"
	case src == sourceLocal:
		return "this index set was built here, not downloaded"
	}
	return ""
}

func (m Model) refreshAllReason() string {
	if r := m.noCorpus(); r != "" {
		return r
	}
	if len(m.lib.refreshable()) == 0 {
		return "there are no index sets to refresh"
	}
	return ""
}

// ---- the question ----

// confState is a one-line question on the footer: y does what it asks, n or Esc
// does nothing and says so.
type confState struct {
	up   bool
	text string
	no   string
	yes  func(Model) (tea.Model, tea.Cmd)
}

func (m Model) confKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch s := msg.String(); s {
	case "ctrl+c":
		m.log.Event("quit", "key", s)
		return m, tea.Quit
	case "y", "Y":
		c := m.conf
		m.conf = confState{}
		return c.yes(m)
	case "n", "N", "esc":
		c := m.conf
		m.conf = confState{}
		m.status = c.no
	}
	return m, nil
}

// size says a number of bytes the way a reader reads it.
func size(n int64) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MiB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f KiB", float64(n)/(1<<10))
	}
	return fmt.Sprintf("%d bytes", n)
}

// cost is how much a download is, from what the manifest lists: the file
// count is exact, the size a lower bound (the page-text files' sizes are not listed).
func cost(files int, bytes int64) string {
	if bytes == 0 {
		return fmt.Sprintf("about %d files (size not listed)", files)
	}
	return fmt.Sprintf("about %d files, at least %s,", files, size(bytes))
}

// ---- the rows ----

func (m Model) askDownload() (tea.Model, tea.Cmd) {
	r := m.siteProbe()
	if r == nil || r.found == nil {
		return m, nil
	}
	f, host, key := r.found, hostOf(m.pageOrigin()), siteSetName(m.pageOrigin())
	m.conf = confState{up: true,
		text: fmt.Sprintf("download %s from %s? (y/n)", cost(f.Files, f.Bytes), host),
		no:   "not downloaded",
		yes: func(m Model) (tea.Model, tea.Cmd) {
			m.busy, m.status = true, "downloading from "+host
			notify := m.notify
			return m, m.libraryCmd("download", func(ctx context.Context, db *corpus.DB, run *remote.Client, id int) (string, error) {
				run.Progress = downloadProgress(notify, id, "downloading", host)
				rs, err := db.AddRemoteSet(ctx, key, sourceMirror, f.Manifest)
				if err != nil {
					return "", err
				}
				return fmt.Sprintf("downloaded %d files and the manifest from %s as an index set", max(rs.Files-1, 0), host), nil
			})
		}}
	return m, nil
}

func (m Model) askReference() (tea.Model, tea.Cmd) {
	r := m.siteProbe()
	if r == nil || r.found == nil {
		return m, nil
	}
	f, host, key := r.found, hostOf(m.pageOrigin()), siteSetName(m.pageOrigin())
	m.conf = confState{up: true,
		text: fmt.Sprintf("keep only the manifest (%s) from %s? Each search will fetch index files from it, which can show what you search for. (y/n)", size(f.ManifestBytes), host),
		no:   "not added",
		yes: func(m Model) (tea.Model, tea.Cmd) {
			m.busy, m.status = true, "adding the reference to "+host
			return m, m.libraryCmd("reference", func(ctx context.Context, db *corpus.DB, _ *remote.Client, _ int) (string, error) {
				if _, err := db.AddRemoteSet(ctx, key, sourceReference, f.Manifest); err != nil {
					return "", err
				}
				return "added " + host + " as a referenced index set", nil
			})
		}}
	return m, nil
}

func (m Model) askRemove() (tea.Model, tea.Cmd) {
	host, key := hostOf(m.pageOrigin()), siteSetName(m.pageOrigin())
	m.conf = confState{up: true,
		text: fmt.Sprintf("delete %s's index set? Its downloaded files will be deleted. (y/n)", host),
		no:   "not deleted",
		yes: func(m Model) (tea.Model, tea.Cmd) {
			m.busy, m.status = true, "removing"
			return m, m.libraryCmd("delete", func(ctx context.Context, db *corpus.DB, _ *remote.Client, _ int) (string, error) {
				if _, err := db.Forget(ctx, key); err != nil {
					return "", err
				}
				return "deleted " + host + "'s index set", nil
			})
		}}
	return m, nil
}

// libMsg is the end of a change to the Library.
type libMsg struct {
	status string
	err    error
	id     int
	what   string
	stop   bool // the reader cancelled it
}

// libraryCmd opens the corpus (making it when it is not there yet), runs one
// change with cmarkfind's own call and closes it. A corpus another program
// holds is "busy", and a failed change leaves the Library as it was.
// what names the change for Esc; do is also given the client it downloads
// with and the task's id, to say how far it is.
func (m Model) libraryCmd(what string, do func(context.Context, *corpus.DB, *remote.Client, int) (string, error)) tea.Cmd {
	ix, log, pub := m.index(), m.log, m.published
	parent, id := m.tasks.start(false, what)
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(debuglog.WithContext(parent, log), fillTimeout) // a download is a file a second
		defer cancel()
		msg := libMsg{id: id, what: what}
		db, err := corpus.OpenConfig(ix)
		if err != nil {
			msg.err = libraryError(err)
			return msg
		}
		defer db.Close()
		run := pub.Run()
		db.SetClient(run)
		status, err := do(ctx, db, run, id)
		if err != nil {
			msg.err, msg.stop = libraryError(err), cancelled(parent, err)
			return msg
		}
		msg.status = status
		return msg
	}
}

// libraryError says a failure in terms a reader can act on.
func libraryError(err error) error {
	switch {
	case errors.Is(err, corpus.ErrLocked):
		return errors.New("the index sets are busy; try again")
	case errors.Is(err, remote.ErrRollback):
		return errors.New("refused: that index is older than the one already here")
	}
	return err
}

func (m Model) libraryDone(msg libMsg) Model {
	m.busy = false
	m.tasks.finish(msg.id)
	if msg.stop {
		m.status = msg.what + " cancelled; the index sets are unchanged"
	} else if msg.err != nil {
		m.status = firstLine(msg.err.Error())
	} else {
		m.status = msg.status
	}
	return m
}

// ---- refresh ----

// newerSet is a downloaded index whose site publishes a higher generation.
type newerSet struct {
	name  string
	files int
	bytes int64
}

// refreshCheck is what looking at the manifests found: no file is fetched to learn it.
type refreshCheck struct {
	names []string
	all   bool
	newer []newerSet
	held  map[string]uint64
	site  map[string]uint64
}

// refreshCheckMsg carries a refreshCheck back.
type refreshCheckMsg struct {
	check refreshCheck
	err   error
	id    int
	stop  bool // the reader cancelled it
}

// checkRefresh reads the manifest of each set (cheap: no shard is fetched) and
// says which downloaded ones have a newer generation to download.
func (m Model) checkRefresh(names []string, all bool) tea.Cmd {
	ix, log, pub := m.index(), m.log, m.published
	parent, id := m.tasks.start(false, "refresh")
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(debuglog.WithContext(parent, log), 5*time.Minute)
		defer cancel()
		db, err := corpus.OpenConfig(ix)
		if err != nil {
			return refreshCheckMsg{err: libraryError(err), id: id}
		}
		defer db.Close()
		c := refreshCheck{names: names, all: all, held: map[string]uint64{}, site: map[string]uint64{}}
		run := pub.Run()
		for _, name := range names {
			ri, err := db.RemoteInfoOf(ctx, name)
			if err != nil || ri == nil {
				continue
			}
			c.held[name] = ri.Generation
			f, err := run.Discover(ctx, ri.Manifest)
			if err != nil {
				continue // the refresh itself says why
			}
			c.site[name] = f.Generation
			if src, _ := db.SetSource(ctx, name); src == sourceMirror && f.Generation > ri.Generation {
				c.newer = append(c.newer, newerSet{name, f.Files, f.Bytes})
			}
		}
		return refreshCheckMsg{check: c, id: id, stop: parent.Err() != nil}
	}
}

// refreshChecked acts on what the check found: it asks first when a downloaded
// index is newer, and otherwise refreshes at once (an equal generation fetches
// nothing, a reference replaces only its manifest).
func (m Model) refreshChecked(msg refreshCheckMsg) (tea.Model, tea.Cmd) {
	m.busy = false
	m.tasks.finish(msg.id)
	if msg.stop {
		m.status = "refresh cancelled; the index sets are unchanged"
		return m, nil
	}
	if msg.err != nil {
		m.status = firstLine(msg.err.Error())
		return m, nil
	}
	c := msg.check
	if len(c.newer) == 0 {
		m.busy, m.status = true, "refreshing"
		return m, m.refreshApply(c)
	}
	var text string
	if !c.all {
		n := c.newer[0]
		text = fmt.Sprintf("download %s from %s? (y/n)", cost(n.files, n.bytes), hostOf(n.name))
	} else {
		files, bytes := 0, int64(0)
		for _, n := range c.newer {
			files += n.files
			bytes += n.bytes
		}
		noun := "indexes are"
		if len(c.newer) == 1 {
			noun = "index is"
		}
		text = fmt.Sprintf("%d %s newer: %s download? (y/n)", len(c.newer), noun, cost(files, bytes))
	}
	m.conf = confState{up: true, text: text, no: "not refreshed",
		yes: func(m Model) (tea.Model, tea.Cmd) {
			m.busy, m.status = true, "refreshing"
			return m, m.refreshApply(c)
		}}
	return m, nil
}

// refreshApply refreshes each set with cmarkfind's own call and says what
// happened, in counts when there was more than one. Every set is tried; the
// first failure is named.
func (m Model) refreshApply(c refreshCheck) tea.Cmd {
	notify := m.notify
	return m.libraryCmd("refresh", func(ctx context.Context, db *corpus.DB, run *remote.Client, id int) (string, error) {
		refreshed, current, refused, failed := 0, 0, 0, 0
		var first, last string
		for _, name := range c.names {
			host := hostOf(name)
			run.Progress = downloadProgress(notify, id, "refreshing", host)
			rs, err := db.RefreshRemoteSet(ctx, name)
			if cancelled(ctx, err) {
				if refreshed == 0 {
					return "", err
				}
				return fmt.Sprintf("refresh cancelled after %d of %d", refreshed, len(c.names)), nil
			}
			switch {
			case errors.Is(err, remote.ErrRollback):
				refused++
				last = fmt.Sprintf("refused: %s's index (generation %d) is older than the one already here (generation %d)", host, c.site[name], c.held[name])
			case err != nil:
				failed++
				last = host + ": " + reason(err)
				if first == "" {
					first = last
				}
			case rs.Changed:
				refreshed++
				last = fmt.Sprintf("refreshed %s's index set to generation %d", host, rs.Generation)
			default:
				current++
				last = fmt.Sprintf("%s's index is already current (generation %d)", host, rs.Generation)
			}
		}
		if !c.all {
			if failed > 0 {
				return "", errors.New(first)
			}
			return last, nil
		}
		s := fmt.Sprintf("refreshed %d, current %d", refreshed, current)
		if refused > 0 {
			s += fmt.Sprintf(", refused %d", refused)
		}
		if failed > 0 {
			s += fmt.Sprintf(", failed %d (%s)", failed, first)
		}
		return s, nil
	})
}

// reason says a failure briefly: an unreachable site is that.
func reason(err error) string {
	if errors.Is(err, fetch.ErrUnavailable) {
		return "unreachable"
	}
	return firstLine(libraryError(err).Error())
}

// ---- Library Contents ----

// mdText makes stored text safe to put in Markdown: control characters go and
// every character that could start markup is escaped, so a set's name is shown
// as text and makes no link.
func mdText(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f):
		case strings.ContainsRune("\\`*_{}[]()<>#+!|~&", r):
			b.WriteByte('\\')
			b.WriteRune(r)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

var sourceWords = map[string]string{sourceLocal: "built", sourceMirror: "downloaded", sourceReference: "referenced"}

// libraryMarkdown lists every set: its name, how it got here, its generation
// (for a downloaded or referenced one), its pages and when it was last checked.
func (m Model) libraryMarkdown() string {
	var b strings.Builder
	b.WriteString("# Index sets\n\n")
	if !m.libraryAvailable() {
		b.WriteString("There are no index sets yet.\n")
		return b.String()
	}
	db, err := corpus.OpenConfig(m.index())
	if err != nil {
		return b.String() + "The index sets could not be read: " + mdText(libraryError(err).Error()) + "\n"
	}
	defer db.Close()
	ctx := context.Background()
	sets, err := db.Sets(ctx)
	if err != nil || len(sets) == 0 {
		b.WriteString("There are no index sets yet.\n")
		return b.String()
	}
	for _, s := range sets {
		line := fmt.Sprintf("- %s — %s", mdText(s.Name), sourceWords[s.Source])
		if s.Source != sourceLocal {
			if ri, err := db.RemoteInfoOf(ctx, s.Name); err == nil && ri != nil {
				line += fmt.Sprintf(", generation %d", ri.Generation)
				pages := s.Pages
				if pages == 0 {
					pages = publishedCount(db, s.Name)
				}
				line += fmt.Sprintf(", %d %s", pages, plural(pages, "page", "pages"))
				if ri.CheckedAt != "" {
					line += ", checked " + mdText(ri.CheckedAt)
				}
				b.WriteString(line + "\n")
				continue
			}
		}
		line += fmt.Sprintf(", %d %s", s.Pages, plural(s.Pages, "page", "pages"))
		if s.Ignored {
			line += ", left out of searches"
		}
		b.WriteString(line + "\n")
	}
	return b.String()
}

// publishedCount is how many pages a downloaded or referenced index holds.
func publishedCount(db *corpus.DB, name string) int {
	ix, err := index.Open(db.SetIndexDir(name))
	if err != nil {
		return 0
	}
	return ix.Count()
}

// askReplace is Replace Index Set: it asks, then makes the index set of this
// site anew from the manifest it recorded, keeping its kind. The held copy stays
// until the new one is whole, so a failure leaves the index set as it was.
func (m Model) askReplace() (tea.Model, tea.Cmd) {
	host, key := hostOf(m.pageOrigin()), siteSetName(m.pageOrigin())
	m.conf = confState{up: true,
		text: fmt.Sprintf("replace %s's index set with a fresh copy fetched from %s? (y/n)", host, host),
		no:   "not replaced",
		yes: func(m Model) (tea.Model, tea.Cmd) {
			m.busy, m.status = true, "replacing "+host+"'s index set"
			notify := m.notify
			return m, m.libraryCmd("replace", func(ctx context.Context, db *corpus.DB, run *remote.Client, id int) (string, error) {
				run.Progress = downloadProgress(notify, id, "replacing", host)
				if _, err := db.ReplaceRemoteSet(ctx, key); err != nil {
					if errors.Is(err, corpus.ErrLocked) {
						return "", err
					}
					return "", fmt.Errorf("not replaced: %s: %w", host, err)
				}
				return "replaced " + host + "'s index set", nil
			})
		}}
	return m, nil
}
