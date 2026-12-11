package ui

import (
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"

	tea "charm.land/bubbletea/v2"
	"github.com/rsdoiel/cmarkbrowser/internal/bookmarks"
	"github.com/rsdoiel/cmarkbrowser/internal/config"
)

// Import and Export Bookmarks on the File menu (cmarkbrowser DR-0014).

// exportReason is why Export Bookmarks does not apply.
func (m Model) exportReason() string {
	if _, err := os.Stat(m.bookmarksFile()); err != nil {
		return "no bookmarks yet"
	}
	return ""
}

// importBookmarks adds the bookmarks of the file at path to the bookmarks file,
// and shows them when that file is the page being read.
func (m Model) importBookmarks(path string) (tea.Model, tea.Cmd) {
	r, err := m.addFrom(path)
	m.log.Event("bookmarks.import", "path", path, "added", r.Added, "duplicate", r.Duplicate, "skipped", r.Skipped, "err", err)
	if err != nil {
		m.status = "not imported: " + err.Error()
		return m, nil
	}
	report := fmt.Sprintf("imported: added %d, already there %d, skipped %d (no web address)", r.Added, r.Duplicate, r.Skipped)
	if r.Added > 0 && m.showingBookmarks() {
		next, cmd := m.reload()
		m = next.(Model)
		m.after = report
		return m, cmd
	}
	m.status = report
	return m, nil
}

func (m Model) addFrom(path string) (bookmarks.Imported, error) {
	var none bookmarks.Imported
	format, err := bookmarks.FormatOf(path)
	if err != nil {
		return none, err
	}
	src, err := os.ReadFile(path)
	if err != nil {
		return none, err
	}
	file := m.bookmarksFile()
	list, err := os.ReadFile(file)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return none, err
	}
	r, err := bookmarks.Import(list, src, format)
	if err != nil || r.Added == 0 {
		return r, err
	}
	if err := config.MakeParent(file); err != nil {
		return none, err
	}
	if err := bookmarks.Replace(file, r.Data); err != nil {
		return none, err
	}
	return r, nil
}

// showingBookmarks says whether the page on screen is the bookmarks file.
func (m Model) showingBookmarks() bool {
	if m.view == nil {
		return false
	}
	abs, err := filepath.Abs(m.bookmarksFile())
	return err == nil && m.view.Page.URL == (&url.URL{Scheme: "file", Path: abs}).String()
}

// exportBookmarks writes the bookmarks to path in the format its name asks for,
// asking before replacing a file.
func (m Model) exportBookmarks(path string) (tea.Model, tea.Cmd) {
	failed := func(m Model, why string) (tea.Model, tea.Cmd) {
		m.status = "not exported: " + why
		m.log.Event("bookmarks.export", "path", path, "ok", false, "err", why)
		return m, nil
	}
	format, err := bookmarks.FormatOf(path)
	if err != nil {
		return failed(m, err.Error())
	}
	list, err := os.ReadFile(m.bookmarksFile())
	if err != nil {
		return failed(m, err.Error())
	}
	out, err := bookmarks.Export(list, format)
	if err != nil {
		return failed(m, err.Error())
	}
	n := len(bookmarks.Parse(list).Bookmarks())
	write := func(m Model) (tea.Model, tea.Cmd) {
		if err := bookmarks.Replace(path, out); err != nil {
			return failed(m, err.Error())
		}
		noun := "bookmarks"
		if n == 1 {
			noun = "bookmark"
		}
		m.status = fmt.Sprintf("exported %d %s to %s", n, noun, path)
		m.log.Event("bookmarks.export", "path", path, "ok", true)
		return m, nil
	}
	fi, err := os.Stat(path)
	switch {
	case err != nil:
		return write(m)
	case fi.IsDir():
		return failed(m, path+" is a folder")
	case !fi.Mode().IsRegular():
		return failed(m, path+" is not a file")
	}
	m.conf = confState{up: true, text: "replace " + path + "? (y/n)", no: "not exported", yes: write}
	return m, nil
}
