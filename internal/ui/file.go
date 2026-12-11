package ui

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/rsdoiel/cmarkbrowser/internal/bookmarks"
	"github.com/rsdoiel/cmarkbrowser/internal/browse"
	"github.com/rsdoiel/cmarkbrowser/internal/safe"
	"github.com/rsdoiel/markdownweb/local"
)

// The File menu (cmarkbrowser DR-0009): Open Local File, Open Recent and Save
// As. A file is read only when the person types its path here, names it on the
// command line or opens their own bookmarks and history; Open URL and a page's
// links never read one.

// What a typed path is for.
const (
	pathOpen   = "open"
	pathSave   = "save"
	pathImport = "import"
	pathExport = "export"
)

// pathLabels are the prompts, by what the path is for.
var pathLabels = map[string]string{
	pathOpen:   "open file: ",
	pathSave:   "save as: ",
	pathImport: "import bookmarks from: ",
	pathExport: "export bookmarks to: ",
}

// openPathPrompt starts typing a path. For Save As the page on screen now is
// the one that will be saved, whatever loads while the path is typed.
func (m Model) openPathPrompt(kind string) Model {
	m.pathKind, m.pathText, m.pathHint, m.status = kind, "", "", ""
	m.saving = m.view
	return m
}

func (m Model) closePathPrompt() Model {
	m.pathKind, m.pathText, m.pathHint, m.saving = "", "", "", nil
	return m
}

// pathKey handles a key while a path is being typed. Every key goes to the
// prompt.
func (m Model) pathKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	s := msg.String()
	m.pathHint = ""
	switch {
	case s == "ctrl+c":
		m.log.Event("quit", "key", s)
		return m, tea.Quit
	case s == "esc":
		return m.closePathPrompt(), nil
	case s == "tab":
		m.pathText, m.pathHint = complete(m.pathText)
	case s == "enter":
		kind, typed, view := m.pathKind, strings.TrimSpace(m.pathText), m.saving
		m = m.closePathPrompt()
		switch {
		case typed == "":
			return m, nil
		case kind == pathSave:
			return m.saveAs(view, expand(typed))
		case kind == pathImport:
			return m.importBookmarks(expand(typed))
		case kind == pathExport:
			return m.exportBookmarks(expand(typed))
		}
		return m.openPath(expand(typed))
	case s == "backspace":
		if m.pathText == "" {
			return m.closePathPrompt(), nil
		}
		_, size := utf8.DecodeLastRuneInString(m.pathText)
		m.pathText = m.pathText[:len(m.pathText)-size]
	case s == "ctrl+u":
		m.pathText = ""
	case msg.Text != "":
		m.pathText += msg.Text
	}
	return m, nil
}

// pathFooter is the prompt in the footer. A path too long for the window shows
// its end, where it is being typed.
func (m Model) pathFooter() string {
	label := pathLabels[m.pathKind]
	text, hint := safe.Line(m.pathText), ""
	if m.pathHint != "" {
		hint = "  " + safe.Line(m.pathHint)
	}
	room := m.w - len([]rune(label)) - 1 // the cursor
	if r := []rune(text); room > 1 && len(r) > room {
		text = "…" + string(r[len(r)-room+1:])
	}
	return label + text + "▏" + hint
}

// expand turns a leading ~ into the home directory. Nothing else is expanded.
func expand(p string) string {
	if p != "~" && !strings.HasPrefix(p, "~/") && !strings.HasPrefix(p, "~"+string(filepath.Separator)) {
		return p
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return p
	}
	return home + p[1:]
}

// complete extends the last name of a typed path as far as the files there
// agree, and says what the choices are when they are several. Hidden files are
// offered only to a name that starts with a dot.
func complete(typed string) (string, string) {
	if typed == "~" {
		return "~" + string(filepath.Separator), ""
	}
	at := strings.LastIndexFunc(typed, func(r rune) bool { return r == '/' || r == filepath.Separator }) + 1
	dir, base := typed[:at], typed[at:]
	read := expand(dir)
	if read == "" {
		read = "."
	}
	entries, err := os.ReadDir(read)
	if err != nil {
		return typed, "(no such folder)"
	}
	var names []string
	for _, e := range entries {
		n := e.Name()
		if !strings.HasPrefix(n, base) || strings.HasPrefix(n, ".") && !strings.HasPrefix(base, ".") {
			continue
		}
		if fi, err := os.Stat(filepath.Join(read, n)); err == nil && fi.IsDir() {
			n += string(filepath.Separator)
		}
		names = append(names, n)
	}
	switch len(names) {
	case 0:
		return typed, "(no match)"
	case 1:
		return dir + names[0], ""
	}
	same := []rune(names[0])
	for _, n := range names[1:] {
		i := 0
		for _, r := range n {
			if i >= len(same) || same[i] != r {
				break
			}
			i++
		}
		same = same[:i]
	}
	return dir + string(same), "(" + strings.Join(names, " ") + ")"
}

// openPath opens a file or folder the person typed, as the command line does:
// it is a site of its own, with a root its links cannot leave.
func (m Model) openPath(path string) (tea.Model, tea.Cmd) {
	fi, err := os.Stat(path)
	switch {
	case err != nil:
		m.status = "no such file: " + path
		return m, nil
	case !fi.IsDir() && !fi.Mode().IsRegular():
		m.status = "not a file: " + path
		return m, nil
	}
	site, start, err := local.Open(path)
	if err != nil {
		m.status = err.Error()
		return m, nil
	}
	m.log.Event("open.file", "path", start, "root", site.Root)
	return m.openLocal(site, start, "open-file")
}

// recentRows is how many places Open Recent lists.
const recentRows = 10

// recentPlaces reads the web places last visited from the history file; nil
// when there is none.
func (m Model) recentPlaces() []bookmarks.Bookmark {
	if m.histPath == "" {
		return nil
	}
	src, err := os.ReadFile(m.histPath)
	if err != nil {
		return nil
	}
	var out []bookmarks.Bookmark
	for _, b := range bookmarks.Parse(src).Bookmarks() {
		a := strings.ToLower(b.Address)
		if !strings.HasPrefix(a, "http://") && !strings.HasPrefix(a, "https://") {
			continue
		}
		if out = append(out, b); len(out) == recentRows {
			break
		}
	}
	return out
}

// recentItems are the rows of Open Recent below History: a place is run by its
// number, 1 to 9 and 0.
func recentItems(places []bookmarks.Bookmark) []menuItem {
	items := []menuItem{{Sep: true}}
	for i, p := range places {
		n := strconv.Itoa((i + 1) % 10)
		title := []rune(safe.Line(p.Title))
		if len(title) > 48 {
			title = append(title[:47], '…')
		}
		addr := safe.Line(p.Address)
		items = append(items, menuItem{Label: n + "  " + string(title), Mnemonic: rune(n[0]), Run: func(m Model) (tea.Model, tea.Cmd) {
			m.busy, m.status = true, "loading "+addr
			return m, m.load(addr, -1, "recent")
		}})
	}
	return items
}

// saveReason is why Save As does not apply.
func (m Model) saveReason() string {
	switch {
	case m.view == nil:
		return "no page"
	case m.view.Page.Reader:
		return "a reader view has no Markdown source"
	case m.view.Page.Raw == "":
		return "no source to save"
	case cut(m.view):
		return "only part of it was read"
	}
	return ""
}

// cut reports whether a source was too big and only its start is held: saving
// it would look like saving the file.
func cut(v *browse.View) bool {
	return v.Page.Kind != "" && strings.Contains(v.Page.Body, "\n*Cut at ")
}

// saveAs writes the page's source to path, asking before replacing a file.
func (m Model) saveAs(v *browse.View, path string) (tea.Model, tea.Cmd) {
	if v == nil {
		return m, nil
	}
	write := func(m Model) (tea.Model, tea.Cmd) {
		if err := writeByRename(path, v.Page.Raw); err != nil {
			m.status = "not saved: " + err.Error()
			m.log.Event("save", "path", path, "ok", false, "err", err)
			return m, nil
		}
		m.status = "saved to " + path
		m.log.Event("save", "path", path, "ok", true)
		return m, nil
	}
	fi, err := os.Stat(path)
	switch {
	case err != nil:
		return write(m)
	case fi.IsDir():
		m.status = "not saved: " + path + " is a folder"
	case !fi.Mode().IsRegular():
		m.status = "not saved: " + path + " is not a file"
	default:
		m.conf = confState{up: true, text: "replace " + path + "? (y/n)", no: "not saved", yes: write}
	}
	return m, nil
}

// writeByRename replaces path with content in one step, so an interrupted write
// leaves the old file. A symbolic link stays and its target is written; a file
// keeps its permissions.
func writeByRename(path, content string) error {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	mode := os.FileMode(0o644)
	if fi, err := os.Stat(path); err == nil {
		mode = fi.Mode().Perm()
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".save-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.WriteString(content)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), mode); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
