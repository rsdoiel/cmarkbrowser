package ui

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/rsdoiel/cmarkbrowser/internal/bookmarks"
	"github.com/rsdoiel/cmarkbrowser/internal/edit"
)

// Edit Bookmarks (cmarkbrowser DR-0009 items 8, 10 and 20): the reader edits a
// copy, sees what changed and says whether to take it. A copy that is not taken
// is kept.

// bmEditedMsg is the end of the editor session on a copy of the bookmarks.
type bmEditedMsg struct {
	err        error
	file, copy string
	was        []byte // the bookmarks file as it was copied
}

// bmReview is an edited copy waiting for the reader's answer.
type bmReview struct {
	file, copy     string
	was, now       []byte
	text, question string
}

func (m Model) editBookmarksReason() string {
	if _, err := os.Stat(m.bookmarksFile()); err != nil {
		return "no bookmarks yet"
	}
	return ""
}

// editBookmarks copies the bookmarks file beside itself and hands the copy to
// the editor.
func (m Model) editBookmarks() (tea.Model, tea.Cmd) {
	file := m.bookmarksFile()
	was, err := os.ReadFile(file)
	if err != nil {
		m.status = "cannot edit the bookmarks: " + err.Error()
		return m, nil
	}
	base := filepath.Base(file)
	copied, err := edit.SaveCopy(filepath.Dir(file), strings.TrimSuffix(base, filepath.Ext(base))+"-edited.md", string(was))
	if err != nil {
		m.status = "cannot save a copy to edit: " + err.Error()
		return m, nil
	}
	if fi, err := os.Stat(file); err == nil {
		os.Chmod(copied, fi.Mode().Perm())
	}
	cmd, err := edit.Command(os.Getenv, copied)
	if err != nil {
		os.Remove(copied)
		m.status = err.Error()
		return m, nil
	}
	m.log.Event("edit", "file", copied, "in_place", false, "editor", cmd.Args[0])
	return m, runEditor(cmd, func(err error) tea.Msg {
		return bmEditedMsg{err: err, file: file, copy: copied, was: was}
	})
}

// kept is the status for a copy that was not taken, shown whole so the reader
// can find it.
func (m Model) kept(why, copied string) Model {
	m.status = why + "; your edited copy is " + copied
	m.wrapped = m.status
	return m
}

// bookmarksEdited lists what the editor left and asks about it.
func (m Model) bookmarksEdited(msg bmEditedMsg) Model {
	m.log.Event("edit.done", "copy", msg.copy, "err", msg.err)
	now, err := os.ReadFile(msg.copy)
	if err != nil {
		m.status = "nothing was changed: " + err.Error()
		return m
	}
	same := bytes.Equal(now, msg.was)
	switch {
	case same && msg.err != nil:
		os.Remove(msg.copy)
		m.status = "editor: " + msg.err.Error() + "; nothing was changed"
		return m
	case same:
		os.Remove(msg.copy)
		m.status = "no changes to the bookmarks"
		return m
	case msg.err != nil:
		return m.kept("editor: "+msg.err.Error(), msg.copy)
	case changedSince(msg.file, msg.was):
		return m.kept("the bookmarks file changed meanwhile and was not touched", msg.copy)
	}
	m.review = &bmReview{file: msg.file, copy: msg.copy, was: msg.was, now: now,
		text:     changesText(msg.was, now),
		question: "replace the bookmarks with your copy? (y/n)"}
	m.menu, m.dlg = menuState{}, dlgState{}
	return m.openInfo(infoBmEdit)
}

// changedSince reports whether the file no longer holds was.
func changedSince(file string, was []byte) bool {
	now, err := os.ReadFile(file)
	return err != nil || !bytes.Equal(now, was)
}

// changesText lists the bookmarks added, retitled and removed.
func changesText(was, now []byte) string {
	added, retitled, removed := bookmarks.Differences(bookmarks.Parse(was).Bookmarks(), bookmarks.Parse(now).Bookmarks())
	var b strings.Builder
	where := func(m bookmarks.Bookmark) string {
		if len(m.Folder) == 0 {
			return ""
		}
		return "  [" + strings.Join(m.Folder, " / ") + "]"
	}
	list := func(name string, l []bookmarks.Bookmark) {
		if len(l) == 0 {
			return
		}
		fmt.Fprintf(&b, "%s (%d)\n", name, len(l))
		for _, m := range l {
			fmt.Fprintf(&b, "  %s%s\n    %s\n", m.Title, where(m), m.Address)
		}
		b.WriteString("\n")
	}
	list("Added", added)
	if len(retitled) > 0 {
		fmt.Fprintf(&b, "Retitled (%d)\n", len(retitled))
		for _, r := range retitled {
			fmt.Fprintf(&b, "  %s → %s%s\n    %s\n", r.Old.Title, r.New.Title, where(r.New), r.New.Address)
		}
		b.WriteString("\n")
	}
	list("Removed", removed)
	if b.Len() == 0 {
		return "No bookmark was added, retitled or removed; the order or other text of the file changed."
	}
	return b.String()
}

// reviewKey handles the keys that answer the question; ok is false for a key
// that is left to the view.
func (m Model) reviewKey(key string) (_ Model, _ tea.Cmd, ok bool) {
	r := m.review
	switch key {
	case "y", "Y", "n", "N", "esc", "q":
	default:
		return m, nil, false
	}
	m.review, m.info = nil, infoState{}
	if key != "y" && key != "Y" {
		return m.kept("nothing was changed", r.copy), nil, true
	}
	if changedSince(r.file, r.was) {
		return m.kept("the bookmarks file changed meanwhile and was not touched", r.copy), nil, true
	}
	err := writeByRename(r.file, string(r.now))
	m.log.Event("bookmarks.save", "file", r.file, "ok", err == nil, "err", err)
	if err != nil {
		return m.kept("not saved: "+err.Error(), r.copy), nil, true
	}
	if err := os.Remove(r.copy); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return m.kept("bookmarks saved, but the copy was not removed", r.copy), nil, true
	}
	next, cmd := m.bookmarksSaved(r.file, "bookmarks saved", "edit-bookmarks")
	return next, cmd, true
}

// bookmarksSaved says what was saved and, when the bookmarks page is showing,
// reads it again where it was left.
func (m Model) bookmarksSaved(file, done, why string) (Model, tea.Cmd) {
	m.status = done
	if !m.showsFile(file) {
		return m, nil
	}
	m.busy, m.after = true, done
	return m, m.loadFile(file, m.idx, why)
}
