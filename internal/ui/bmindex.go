package ui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/rsdoiel/cmarkbrowser/internal/config"
	"github.com/rsdoiel/cmarkfind/corpus"
	"github.com/rsdoiel/markdownweb/debuglog"
	"github.com/rsdoiel/markdownweb/fetch"
	"github.com/rsdoiel/markdownweb/toc"
)

// bookmarksSet is the name of the index set made from the bookmarks file
// (cmarkbrowser DR-0008 item 25, cmarkfind DR-0033).
const bookmarksSet = "bookmarks"

// bookmarksMsg is the answer of Build Bookmarks Index Set.
type bookmarksMsg struct {
	rep  *corpus.FillReport
	err  error
	file string
	id   int
	stop bool // the reader cancelled it
}

// bookmarksIndexReason is why Build Bookmarks Index Set does not apply.
func (m Model) bookmarksIndexReason() string {
	if r := m.noCorpus(); r != "" {
		return r
	}
	if m.corpusPersonal && config.InWorkspace() {
		return "needs its own .cmarkfind" // it would replace the personal set (DR-0010, item 10)
	}
	if _, err := os.Stat(m.bookmarksFile()); err != nil {
		return "no bookmarks file"
	}
	return ""
}

// buildBookmarks builds the index set of the pages the bookmarks file links to,
// in the background as F does and with F's pace; a host that says to stop is
// asked nothing more.
func (m Model) buildBookmarks() (tea.Model, tea.Cmd) {
	if m.filling {
		m.status = "a build is already running"
		return m, nil
	}
	ix, path, ua, pause, log, file := m.index(), m.corpusPath, m.corpusUA, m.fillPause, m.log, m.bookmarksFile()
	m.filling, m.status = true, "building the bookmarks index set…"
	parent, id := m.tasks.start(false, "build")
	tell := buildProgress(m.notify, id, "building")
	build := func(ctx context.Context) bookmarksMsg {
		ctx, cancel := context.WithTimeout(ctx, fillTimeout)
		defer cancel()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return bookmarksMsg{err: err}
		}
		db, err := corpus.OpenConfig(ix)
		if err != nil {
			return bookmarksMsg{err: libraryError(err)}
		}
		defer db.Close()
		db.SetBuildProgress(tell)
		f := fetch.New(fetch.Options{UserAgent: ua, Pause: pause, Robots: true, StrictRobots: true})
		rep, err := db.FillLinks(ctx, f, bookmarksSet, file, toc.Limits{})
		return bookmarksMsg{rep: rep, err: err, file: file}
	}
	return m, func() tea.Msg {
		ctx := debuglog.WithContext(parent, log)
		msg := build(ctx)
		msg.id, msg.stop = id, cancelled(ctx, msg.err)
		return msg
	}
}

// bookmarksBuilt says what the build did.
func (m Model) bookmarksBuilt(msg bookmarksMsg) Model {
	m.filling = false
	m.tasks.finish(msg.id)
	if msg.stop {
		m.status = "build cancelled, nothing written"
		return m
	}
	r := msg.rep
	why := ""
	if msg.err != nil {
		why = firstLine(msg.err.Error())
	}
	switch {
	case errors.Is(msg.err, corpus.ErrCollectionRoot):
		m.status = "not built: " + why + "; cmarkfind indexer delete " + bookmarksSet
		return m
	case r == nil, errors.Is(msg.err, corpus.ErrLocked):
		m.status = "not built: " + why
		return m
	case r.NothingRead:
		s := fmt.Sprintf("not built: no page read, %d failed", r.Failed)
		if r.Kept {
			s += "; the held index set is kept"
		}
		m.status = s + "; " + why
		return m
	case r.Listed == 0:
		s := "no web links in " + msg.file
		if r.Gone > 0 {
			s += "; the " + bookmarksSet + " index set was removed"
		}
		m.status = s
		return m
	case r.Listed == r.Forbidden && msg.err != nil:
		m.status = "not built: " + why
		return m
	}
	done := r.Added + r.Updated + r.Unchanged
	s := fmt.Sprintf("built %s into the %s index set", count(done, "page", "pages"), bookmarksSet)
	for _, n := range []struct {
		n    int
		what string
	}{{r.Missing, "missing"}, {r.Skipped, "not Markdown"}, {r.Forbidden, "not allowed by robots.txt"}, {r.Failed, "failed"}} {
		if n.n > 0 {
			s += fmt.Sprintf("; %d %s", n.n, n.what)
		}
	}
	if len(r.Dropped) > 0 {
		var hosts []string
		for _, h := range r.Dropped {
			hosts = append(hosts, h.Host)
		}
		s += "; stopped asking " + strings.Join(hosts, ", ")
	}
	if why != "" {
		s += "; " + why
	}
	m.status = s
	return m
}

// count says a number of things.
func count(n int, one, many string) string {
	return fmt.Sprintf("%d %s", n, plural(n, one, many))
}
