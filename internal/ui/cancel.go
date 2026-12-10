package ui

import (
	"context"
	"fmt"
	"slices"
	"sync"

	tea "charm.land/bubbletea/v2"
	"github.com/rsdoiel/cmarkfind/corpus"
	"github.com/rsdoiel/cmarkfind/remote"
	"github.com/rsdoiel/markdownweb/toc"
)

// Cancel and progress: what runs in the background has its own context, which
// Esc cancels, and a download or build says how far it is on the status line.
// A load is a page or a search on its way; a job changes the index sets.

type task struct {
	id     int
	load   bool
	what   string // for a job: what Esc says it is cancelling
	cancel context.CancelFunc
}

// tasks is what is running, shared by every copy of the Model.
type tasks struct {
	mu   sync.Mutex
	last int
	run  []task
}

func (t *tasks) start(load bool, what string) (context.Context, int) {
	ctx, cancel := context.WithCancel(context.Background())
	t.mu.Lock()
	defer t.mu.Unlock()
	t.last++
	t.run = append(t.run, task{t.last, load, what, cancel})
	return ctx, t.last
}

// finish forgets a task and reports whether it was still wanted.
func (t *tasks) finish(id int) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	i := slices.IndexFunc(t.run, func(k task) bool { return k.id == id })
	if i < 0 {
		return false
	}
	t.run[i].cancel()
	t.run = slices.Delete(t.run, i, i+1)
	return true
}

func (t *tasks) live(id int) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return slices.ContainsFunc(t.run, func(k task) bool { return k.id == id })
}

func (t *tasks) any(load bool) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return slices.ContainsFunc(t.run, func(k task) bool { return k.load == load })
}

// cancelLoads cancels and forgets every load: its answer is dropped.
func (t *tasks) cancelLoads() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.run = slices.DeleteFunc(t.run, func(k task) bool {
		if k.load {
			k.cancel()
		}
		return k.load
	})
}

// cancelJob cancels the newest job that is not cancelled yet. It stays until
// its answer says what it had done.
func (t *tasks) cancelJob() (what string, ok bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for i := len(t.run) - 1; i >= 0; i-- {
		if k := &t.run[i]; !k.load && k.what != "" {
			what, k.what = k.what, ""
			k.cancel()
			return what, true
		}
	}
	return "", false
}

// loadTask runs a page load or a search as a command that Esc can cancel.
func (m Model) loadTask(do func(context.Context) tea.Msg) tea.Cmd {
	ctx, id := m.tasks.start(true, "")
	return func() tea.Msg {
		switch msg := do(ctx).(type) {
		case loadMsg:
			msg.id = id
			return msg
		case tocMsg:
			msg.id = id
			return msg
		default:
			return msg
		}
	}
}

// cancelled reports whether a job ended because the reader cancelled it.
func cancelled(ctx context.Context, err error) bool {
	return err != nil && ctx.Err() == context.Canceled
}

// stopLoading is Esc on a page or a search that is on its way.
func (m Model) stopLoading() Model {
	m.tasks.cancelLoads()
	// the finder remembers a cancelled lookup as "no table of contents"
	m.toc = toc.NewFinder()
	m.busy, m.after, m.restoreAddr = false, "", ""
	m.status = "cancelled"
	return m
}

/** WithNotify sets how a download or build tells the program how far it is:
 * send is given each progress message and must pass it back to Update.
 *
 * Parameters:
 *   send (func(tea.Msg)) — usually tea.Program.Send; nil says nothing
 *
 * Returns:
 *   Model — the same browser with progress on
 *
 * Example:
 *   var p *tea.Program
 *   m = m.WithNotify(func(msg tea.Msg) { p.Send(msg) })
 *   p = tea.NewProgram(m)
 */
func (m Model) WithNotify(send func(tea.Msg)) Model {
	m.notify = send
	return m
}

// progressMsg says how far a job is.
type progressMsg struct {
	id   int
	text string
}

// progressed shows it, unless the job was cancelled or a page is on its way.
func (m Model) progressed(msg progressMsg) Model {
	if m.tasks.live(msg.id) && !m.tasks.any(true) {
		m.status = msg.text
	}
	return m
}

// downloadProgress tells how far a mirror of host's index is.
func downloadProgress(send func(tea.Msg), id int, verb, host string) func(remote.Progress) {
	if send == nil {
		return nil
	}
	return func(p remote.Progress) {
		files := fmt.Sprintf("%d %s", p.Done, plural(p.Done, "file", "files"))
		if p.Total > 0 {
			files = fmt.Sprintf("%d of %d files", p.Done, p.Total)
		}
		send(progressMsg{id, fmt.Sprintf("%s: %s, %s from %s", verb, files, size(p.Bytes), host)})
	}
}

// buildProgress tells how far a web build is.
func buildProgress(send func(tea.Msg), id int, what string) func(corpus.BuildProgress) {
	if send == nil {
		return nil
	}
	return func(p corpus.BuildProgress) {
		at := "reading the table of contents"
		switch {
		case p.Phase == corpus.PhaseIndexing:
			at = "writing the index"
		case p.Total > 0:
			at = fmt.Sprintf("%d of %d pages", p.Done, p.Total)
		}
		send(progressMsg{id, what + ": " + at})
	}
}
