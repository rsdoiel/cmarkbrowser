package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const otherList = `<?xml version="1.0"?><opml version="2.0"><head/><body>
<outline text="Imported One" url="https://one.example/"/>
<outline text="mail" url="mailto:x@example.org"/>
</body></opml>`

// transferModel is a browser with its own bookmarks file, holding text when it
// is not "".
func transferModel(t *testing.T, text string) (Model, string) {
	t.Helper()
	_, m := changingPage(t, withFront)
	list := filepath.Join(t.TempDir(), "bookmarks.md")
	if text != "" {
		write(t, list, text)
	}
	return m.WithBookmarks(list), list
}

// enterPath opens a File menu row by its letter and enters a path.
func enterPath(t *testing.T, m Model, letter, path string) Model {
	t.Helper()
	m, _ = pk(t, m, "alt+f", letter)
	m = paste(t, m, path)
	m, _ = pk(t, m, "enter")
	return m
}

func TestImportBookmarksFromTheFileMenu(t *testing.T) {
	m, list := transferModel(t, "- [Mine](https://mine.example/)\n")
	in := filepath.Join(t.TempDir(), "in.opml")
	write(t, in, otherList)
	q, _ := pk(t, m, "alt+f", "i")
	if f := footer(q); !strings.Contains(f, "import bookmarks from:") {
		t.Fatalf("no prompt: %q", f)
	}
	g := enterPath(t, m, "i", in)
	if got := read(list); !strings.Contains(got, "https://one.example/") || !strings.Contains(got, "https://mine.example/") {
		t.Errorf("%q", got)
	}
	if !strings.Contains(g.status, "added 1, already there 0, skipped 1") {
		t.Errorf("status %q", g.status)
	}
	if again := enterPath(t, g, "i", in); !strings.Contains(again.status, "added 0, already there 1") {
		t.Errorf("status %q", again.status)
	}
}

func TestImportOnTheBookmarksPageShowsTheNewOnes(t *testing.T) {
	m, _ := transferModel(t, "- [Mine](https://mine.example/)\n")
	m, _ = pk(t, m, "B")
	in := filepath.Join(t.TempDir(), "in.md")
	write(t, in, "- [Imported Two](https://two.example/)\n")
	g := enterPath(t, m, "i", in)
	if s := screen(g); !strings.Contains(s, "Imported Two") || !strings.Contains(g.status, "added 1") {
		t.Errorf("status %q\n%s", g.status, s)
	}
}

func TestImportSaysWhyItDidNothing(t *testing.T) {
	m, list := transferModel(t, "- [Mine](https://mine.example/)\n")
	dir := t.TempDir()
	write(t, filepath.Join(dir, "bad.opml"), "not xml")
	write(t, filepath.Join(dir, "x.txt"), "")
	for path, want := range map[string]string{
		filepath.Join(dir, "none.md"):  "not imported",
		filepath.Join(dir, "bad.opml"): "not imported",
		filepath.Join(dir, "x.txt"):    ".opml",
		dir + ".md":                    "not imported",
	} {
		if g := enterPath(t, m, "i", path); !strings.Contains(g.status, want) {
			t.Errorf("%s: %q", path, g.status)
		}
	}
	if read(list) != "- [Mine](https://mine.example/)\n" {
		t.Errorf("the list changed: %q", read(list))
	}
}

func TestExportBookmarksFromTheFileMenu(t *testing.T) {
	m, list := transferModel(t, "- [Mine](https://mine.example/) (2026-05-06)\n")
	dir := t.TempDir()
	q, _ := pk(t, m, "alt+f", "e")
	if f := footer(q); !strings.Contains(f, "export bookmarks to:") {
		t.Fatalf("no prompt: %q", f)
	}
	g := enterPath(t, m, "e", filepath.Join(dir, "out.opml"))
	if got := read(filepath.Join(dir, "out.opml")); !strings.Contains(got, `url="https://mine.example/"`) || !strings.Contains(g.status, "exported 1 bookmark to ") {
		t.Errorf("status %q, file %q", g.status, got)
	}
	enterPath(t, m, "e", filepath.Join(dir, "out.md"))
	if read(filepath.Join(dir, "out.md")) != read(list) {
		t.Errorf("%q", read(filepath.Join(dir, "out.md")))
	}
}

func TestExportAsksBeforeReplacing(t *testing.T) {
	m, _ := transferModel(t, "- [Mine](https://mine.example/)\n")
	out := filepath.Join(t.TempDir(), "out.md")
	write(t, out, "old\n")
	q := enterPath(t, m, "e", out)
	if f := footer(q); !strings.Contains(f, "(y/n)") || read(out) != "old\n" {
		t.Fatalf("no question: %q", f)
	}
	if n, _ := pk(t, q, "n"); read(out) != "old\n" || !strings.Contains(n.status, "not exported") {
		t.Errorf("n: %q %q", n.status, read(out))
	}
	pk(t, q, "y")
	if !strings.Contains(read(out), "mine.example") {
		t.Errorf("y: %q", read(out))
	}
}

func TestExportSaysWhyAndEscLeavesThePrompt(t *testing.T) {
	m, _ := transferModel(t, "- [Mine](https://mine.example/)\n")
	dir := t.TempDir()
	os.Mkdir(filepath.Join(dir, "d.md"), 0o755)
	for path, want := range map[string]string{
		filepath.Join(dir, "d.md"):       "is a folder",
		filepath.Join(dir, "a.txt"):      ".opml",
		filepath.Join(dir, "no", "a.md"): "not exported",
	} {
		if g := enterPath(t, m, "e", path); !strings.Contains(g.status, want) {
			t.Errorf("%s: %q", path, g.status)
		}
	}
	e, _ := pk(t, m, "alt+f", "e", "esc")
	if strings.Contains(footer(e), "export bookmarks to:") {
		t.Errorf("prompt still up: %q", footer(e))
	}
}

func TestExportIsGreyedWithNoBookmarks(t *testing.T) {
	m, _ := transferModel(t, "")
	o, _ := pk(t, m, "alt+f")
	if r := rowOf(o, "Export Bookmarks"); !strings.Contains(r, "no bookmarks yet") {
		t.Errorf("%q", r)
	}
}
