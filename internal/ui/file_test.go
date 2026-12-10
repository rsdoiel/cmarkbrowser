package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rsdoiel/cmarkbrowser/internal/history"
	"github.com/rsdoiel/cmarkbrowser/internal/render"
)

// P4 of plans/20261204-v008-plan.md: File, Open Local File, Open Recent and
// Save As (cmarkbrowser DR-0009 items 2, 4, 5, 17, 18 and 21).

func write(t *testing.T, path, text string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(path), 0o755)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(path string) string { b, _ := os.ReadFile(path); return string(b) }

// ---- Open Local File ----

func openLocalFile(t *testing.T, m Model, path string) Model {
	t.Helper()
	m, _ = pk(t, m, "alt+f", "l")
	m = paste(t, m, path)
	m, _ = pk(t, m, "enter")
	return m
}

func TestOpenLocalFileShowsAFileAndFollowsItsSitesLinks(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "a.md"), "# Local A\n\n[b](b.md)\n")
	write(t, filepath.Join(dir, "b.md"), "# Local B\n")
	m := midHistory(t)
	o, _ := pk(t, m, "alt+f", "l")
	if f := footer(o); !strings.HasPrefix(f, "open file: ") {
		t.Fatalf("no prompt: %q", f)
	}
	m = openLocalFile(t, m, filepath.Join(dir, "a.md"))
	if !strings.Contains(screen(m), "Local A") {
		t.Fatalf("not opened: %q\n%s", m.status, screen(m))
	}
	m, _ = pk(t, m, "1", "enter")
	if !strings.Contains(screen(m), "Local B") {
		t.Fatalf("link not followed: %q", m.status)
	}
	m, _ = pk(t, m, "b", "b")
	if !strings.Contains(m.view.Page.URL, "b.md") || strings.HasPrefix(m.view.Page.URL, "file:") {
		t.Errorf("back to the web page: %s", m.view.Page.URL)
	}
}

func TestOpenLocalFileExpandsTildeAndTakesAFolder(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	write(t, filepath.Join(home, "site", "index.md"), "# Home index\n")
	for _, typed := range []string{"~/site/index.md", "~/site", " ~/site/ "} {
		m := openLocalFile(t, midHistory(t), typed)
		if !strings.Contains(screen(m), "Home index") {
			t.Errorf("%q: %q", typed, m.status)
		}
	}
}

func TestOpenLocalFileSaysWhatItCannotOpen(t *testing.T) {
	dir := t.TempDir()
	m := midHistory(t)
	at := m.view.Page.URL
	for typed, want := range map[string]string{
		filepath.Join(dir, "none.md"): "no such file",
		dir:                           "no index.md",
		os.DevNull:                    "not a file",
		"https://example.org/p.md":    "no such file",
	} {
		g := openLocalFile(t, m, typed)
		if !strings.Contains(g.status, want) || g.view.Page.URL != at {
			t.Errorf("%q: status %q", typed, g.status)
		}
	}
}

// A page keeps the site it was opened in: opening another site does not widen
// what its links may read.
func TestALocalPageKeepsItsOwnSiteRoot(t *testing.T) {
	top := t.TempDir()
	write(t, filepath.Join(top, "one", "a.md"), "# One\n\n[out](../secret.md)\n")
	write(t, filepath.Join(top, "secret.md"), "# SECRET\n")
	write(t, filepath.Join(top, "index.md"), "# Wide\n")
	m := openLocalFile(t, midHistory(t), filepath.Join(top, "one", "a.md"))
	m = openLocalFile(t, m, top)
	m, _ = pk(t, m, "b", "1", "enter")
	if strings.Contains(screen(m), "SECRET") || !strings.Contains(m.status, "outside the site root") {
		t.Errorf("status %q:\n%s", m.status, screen(m))
	}
}

func TestTheAddressPromptStillNeverReadsAFile(t *testing.T) {
	f := filepath.Join(t.TempDir(), "a.md")
	write(t, f, "# Local\n")
	m, _ := pk(t, midHistory(t), "o")
	m = paste(t, m, f)
	m, _ = pk(t, m, "enter")
	if strings.Contains(screen(m), "# Local") || !strings.Contains(m.status, "not an address") {
		t.Errorf("status %q", m.status)
	}
}

// ---- Tab completion ----

func TestTabCompletesFileNames(t *testing.T) {
	dir := t.TempDir() + string(filepath.Separator)
	write(t, dir+"notes-one.md", "# 1\n")
	write(t, dir+"notes-two.md", "# 2\n")
	write(t, dir+".hidden.md", "# h\n")
	write(t, dir+"sub/inside.md", "# in\n")
	for _, c := range []struct{ typed, want, hint string }{
		{"no", "notes-", "notes-one.md"},
		{"notes-o", "notes-one.md", ""},
		{"s", "sub" + string(filepath.Separator), ""},
		{"", "", "sub"},
		{".h", ".hidden.md", ""},
		{"zz", "zz", "no match"},
	} {
		m, _ := pk(t, narrow(midHistory(t), 300, 24), "alt+f", "l")
		m = paste(t, m, dir+c.typed)
		m, _ = pk(t, m, "tab")
		if m.pathText != dir+c.want {
			t.Errorf("%q: %q, want %q", c.typed, strings.TrimPrefix(m.pathText, dir), c.want)
		}
		if f := footer(m); c.hint != "" && !strings.Contains(f, c.hint) {
			t.Errorf("%q: footer lacks %q: %q", c.typed, c.hint, f)
		}
		if c.typed == "" && strings.Contains(footer(m), ".hidden") {
			t.Errorf("hidden files offered: %q", footer(m))
		}
	}
}

func TestALongPathShowsItsEnd(t *testing.T) {
	m, _ := pk(t, narrow(midHistory(t), 40, 24), "alt+f", "l")
	m = paste(t, m, "/very/long/"+strings.Repeat("dir/", 20)+"end.md")
	if f := footer(m); !strings.HasPrefix(f, "open file: …") || !strings.HasSuffix(f, "end.md▏") || len([]rune(f)) > 40 {
		t.Errorf("footer %q", f)
	}
}

func TestEscAndBackspaceLeaveThePathPrompt(t *testing.T) {
	m, _ := pk(t, midHistory(t), "alt+f", "l", "q", ":")
	if m.pathText != "q:" || m.menuOpen() {
		t.Fatalf("keys did not go into the prompt: %q", m.pathText)
	}
	if g, _ := pk(t, m, "esc"); strings.HasPrefix(footer(g), "open file:") {
		t.Error("Esc left the prompt")
	}
	m, _ = pk(t, m, "backspace", "backspace", "backspace")
	if strings.HasPrefix(footer(m), "open file:") {
		t.Error("Backspace on an empty prompt did not close it")
	}
}

// ---- Open Recent ----

func recentModel(t *testing.T, n int) (Model, string) {
	t.Helper()
	hist := filepath.Join(t.TempDir(), "history.md")
	srv := site(t)
	for i := n; i >= 1; i-- { // the last recorded is the newest
		url := fmt.Sprintf("%s/c.md?n=%d", srv.URL, i)
		if err := history.Record(hist, fmt.Sprintf("Place %02d", i), url, timeNow()); err != nil {
			t.Fatal(err)
		}
	}
	m := New(srv.URL+"/a.md", render.Glamour{Style: "notty"})
	m = narrow(drive(t, m, m.Init()), 100, 30)
	return m.WithHistory(hist), hist
}

func TestOpenRecentListsTheTenPlacesLastVisited(t *testing.T) {
	m, _ := recentModel(t, 12)
	o, _ := pk(t, m, "alt+f", "r")
	s := screen(o)
	for i := 1; i <= 10; i++ {
		want := fmt.Sprintf("%d  Place %02d", i%10, i)
		if !strings.Contains(s, want) {
			t.Errorf("lacks %q:\n%s", want, s)
		}
	}
	if strings.Contains(s, "Place 11") || strings.Index(s, "History") > strings.Index(s, "Place 01") {
		t.Errorf("more than ten, or History is not first:\n%s", s)
	}
}

func TestAPlaceRunsByNumberOrByEnter(t *testing.T) {
	for keys, want := range map[string]string{"3": "n=3", "0": "n=10"} {
		m, _ := recentModel(t, 12) // a visit reorders the history
		g, _ := pk(t, m, "alt+f", "r", keys)
		if g.menuOpen() || !strings.HasSuffix(g.view.Page.URL, want) {
			t.Errorf("%s: %s", keys, g.view.Page.URL)
		}
	}
	m, _ := recentModel(t, 12)
	g, _ := pk(t, m, "alt+f", "r", "down", "enter")
	if !strings.HasSuffix(g.view.Page.URL, "n=1") {
		t.Errorf("Enter: %s", g.view.Page.URL)
	}
	h, _ := pk(t, m, "alt+f", "r", "h")
	if !strings.Contains(screen(h), "Pages visited") {
		t.Errorf("History: %q", h.status)
	}
}

func TestOpenRecentIsAbsentWithNoHistory(t *testing.T) {
	for name, m := range map[string]Model{
		"off":     midHistory(t),
		"no file": midHistory(t).WithHistory(filepath.Join(t.TempDir(), "none.md")),
	} {
		o, _ := pk(t, m, "alt+f")
		if strings.Contains(screen(o), "Open Recent") {
			t.Errorf("%s: the row is there", name)
		}
	}
}

func TestOpenRecentTakesNothingButWebPlaces(t *testing.T) {
	m, hist := recentModel(t, 1)
	write(t, hist, "- [Zfile](file:///etc/hostname) (x)\n- [Zrel](other.md) (x)\n- [Esc\x07\u009b5m](https://example.org/e.md) (x)\n"+read(hist))
	o, _ := pk(t, m, "alt+f", "r")
	s := screen(o)
	if strings.Contains(s, "Zfile") || strings.Contains(s, "Zrel") || strings.Contains(o.View().Content, "Esc\x07") || strings.Contains(o.View().Content, "\u009b") || !strings.Contains(s, "2  Place 01") {
		t.Errorf("%s", s)
	}
}

// ---- Save As ----

func saveAs(t *testing.T, m Model, path string) Model {
	t.Helper()
	m, _ = pk(t, m, "alt+f", "s")
	m = paste(t, m, path)
	m, _ = pk(t, m, "enter")
	return m
}

const withFront = "---\ntitle: Kept\n---\n# Body\n\n[x](y.md)\n"

func TestSaveAsWritesTheMarkdownWithItsFrontMatter(t *testing.T) {
	_, m := changingPage(t, withFront)
	dir := t.TempDir()
	g := saveAs(t, m, filepath.Join(dir, "out.md"))
	if read(filepath.Join(dir, "out.md")) != withFront || !strings.Contains(g.status, "saved to") {
		t.Errorf("status %q, file %q", g.status, read(filepath.Join(dir, "out.md")))
	}
	if left, _ := os.ReadDir(dir); len(left) != 1 {
		t.Errorf("left behind: %v", left)
	}
}

func TestSaveAsAsksBeforeReplacing(t *testing.T) {
	_, m := changingPage(t, withFront)
	out := filepath.Join(t.TempDir(), "out.md")
	write(t, out, "old\n")
	os.Chmod(out, 0o600)
	q := saveAs(t, m, out)
	if f := footer(q); !strings.Contains(f, "(y/n)") || read(out) != "old\n" {
		t.Fatalf("no question: %q", f)
	}
	if n, _ := pk(t, q, "n"); read(out) != "old\n" || !strings.Contains(n.status, "not saved") {
		t.Errorf("n: %q %q", n.status, read(out))
	}
	pk(t, q, "y")
	if read(out) != withFront {
		t.Errorf("y: %q", read(out))
	}
	if fi, _ := os.Stat(out); fi.Mode().Perm() != 0o600 {
		t.Errorf("permissions changed to %v", fi.Mode().Perm())
	}
}

func TestSaveAsKeepsASymbolicLink(t *testing.T) {
	_, m := changingPage(t, withFront)
	dir := t.TempDir()
	write(t, filepath.Join(dir, "real.md"), "old\n")
	link := filepath.Join(dir, "link.md")
	if err := os.Symlink("real.md", link); err != nil {
		t.Skip(err)
	}
	pk(t, saveAs(t, m, link), "y")
	if fi, _ := os.Lstat(link); fi.Mode()&os.ModeSymlink == 0 || read(filepath.Join(dir, "real.md")) != withFront {
		t.Errorf("link %v, file %q", fi.Mode(), read(filepath.Join(dir, "real.md")))
	}
}

func TestSaveAsSaysWhyItDidNotSave(t *testing.T) {
	_, m := changingPage(t, withFront)
	dir := t.TempDir()
	for path, want := range map[string]string{dir: "is a folder", filepath.Join(dir, "no", "out.md"): "not saved", os.DevNull: "not a file"} {
		if g := saveAs(t, m, path); !strings.Contains(g.status, want) {
			t.Errorf("%s: %q", path, g.status)
		}
	}
}

func TestSaveAsIsGreyedWithAReason(t *testing.T) {
	_, m := changingPage(t, withFront)
	reason := func(m Model) string {
		o, _ := pk(t, m, "alt+f")
		return rowOf(o, "Save As")
	}
	m.view.Page.Reader = true
	if r := reason(m); !strings.Contains(r, "a reader view has no Markdown source") {
		t.Errorf("%q", r)
	}
	m.view.Page.Reader, m.view.Page.Raw = false, ""
	if r := reason(m); !strings.Contains(r, "no source to save") {
		t.Errorf("%q", r)
	}
	m.view.Page.Raw, m.view.Page.Kind, m.view.Page.Body = "x", "text", "```\nx\n```\n\n*Cut at 1048576 bytes.*\n"
	if r := reason(m); !strings.Contains(r, "only part of it was read") {
		t.Errorf("%q", r)
	}
}

func timeNow() time.Time { return time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC) }

func TestSaveAsIsOutOfReachOverHelpAndAbout(t *testing.T) {
	_, m := changingPage(t, withFront)
	for _, open := range []string{"k", "a"} { // Help, Keys and Help, About
		v, _ := pk(t, m, "alt+p", open)
		o, _ := pk(t, v, "alt+f")
		if !v.infoOpen() || o.menuOpen() {
			t.Errorf("%s: view up %v, menu up %v", open, v.infoOpen(), o.menuOpen())
		}
	}
	src, _ := pk(t, m, "alt+v", "s")
	o, _ := pk(t, src, "alt+f")
	if r := rowOf(o, "Save As"); !src.sourceOpen() || strings.Contains(r, "(") {
		t.Errorf("over the source view: %q", r)
	}
}

func TestSaveAsWritesAPageCmarkbrowserBuilt(t *testing.T) {
	m, _ := recentModel(t, 1)
	m, _ = pk(t, m, "H")
	out := filepath.Join(t.TempDir(), "h.md")
	saveAs(t, m, out)
	if !strings.Contains(read(out), "Place 01") {
		t.Errorf("%q %q", m.status, read(out))
	}
}
