package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rsdoiel/cmarkbrowser/internal/config"
)

const feeds = `<?xml version="1.0"?><opml version="2.0"><head/><body>
<outline text="Tools"><outline text="A" url="https://a.example/"/></outline>
<outline text="B" htmlUrl="https://b.example/" xmlUrl="https://b.example/rss"/>
<outline text="mail" url="mailto:x@example.org"/>
</body></opml>`

// transferHome isolates the person's files and works in an empty folder; it
// returns the bookmarks file in use.
func transferHome(t *testing.T) string {
	t.Helper()
	initHome(t)
	p, err := config.Path()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Join(filepath.Dir(p), "bookmarks.md")
}

func put(t *testing.T, path, text string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(path), 0o700)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(path string) string { b, _ := os.ReadFile(path); return string(b) }

func TestImportBookmarksMakesTheFileAndSaysWhatItDid(t *testing.T) {
	list := transferHome(t)
	put(t, "f.opml", feeds)
	code, out, errs := run("import-bookmarks", "f.opml")
	if code != 0 || errs != "" || !strings.Contains(out, "added 2, already there 0, skipped 1") || !strings.Contains(out, list) {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errs)
	}
	if got := read(list); !strings.Contains(got, "- Tools\n") || !strings.Contains(got, "https://b.example/") {
		t.Errorf("%q", got)
	}
	before := read(list)
	code, out, _ = run("import-bookmarks", "f.opml")
	if code != 0 || !strings.Contains(out, "added 0, already there 2") || read(list) != before {
		t.Errorf("again: code %d, %q", code, out)
	}
}

func TestImportBookmarksUsesTheFileTheConfigurationNames(t *testing.T) {
	transferHome(t)
	p, _ := config.Path()
	mine := filepath.Join(filepath.Dir(p), "reading.md")
	put(t, p, "bookmarks: reading.md\n")
	put(t, "in.md", "- [A](https://a.example/)\n")
	if code, _, errs := run("import-bookmarks", "in.md"); code != 0 || !strings.Contains(read(mine), "a.example") {
		t.Errorf("code %d, %q", code, errs)
	}
}

func TestImportBookmarksExitCodes(t *testing.T) {
	list := transferHome(t)
	put(t, list, "- [A](https://a.example/)\n")
	put(t, "bad.opml", "not xml")
	put(t, "x.txt", "")
	for name, c := range map[string]struct {
		args []string
		want int
	}{
		"no file":      {[]string{"import-bookmarks"}, ExitUsage},
		"two files":    {[]string{"import-bookmarks", "a.md", "b.md"}, ExitUsage},
		"extension":    {[]string{"import-bookmarks", "x.txt"}, ExitUsage},
		"missing":      {[]string{"import-bookmarks", "none.md"}, ExitNoInput},
		"not an OPML":  {[]string{"import-bookmarks", "bad.opml"}, ExitData},
		"export's opt": {[]string{"import-bookmarks", "-opml", "bad.opml"}, ExitUsage},
	} {
		code, out, errs := run(c.args...)
		if code != c.want || out != "" || strings.Count(errs, "\n") != 1 {
			t.Errorf("%s: code %d (want %d), stdout %q, stderr %q", name, code, c.want, out, errs)
		}
	}
	if read(list) != "- [A](https://a.example/)\n" {
		t.Errorf("the list changed: %q", read(list))
	}
}

func TestExportBookmarksPrintsMarkdownOrWithOpmlAnOutline(t *testing.T) {
	list := transferHome(t)
	const text = "# Mine\n\n- [A](https://a.example/) (2026-05-06)\n"
	put(t, list, text)
	code, out, errs := run("export-bookmarks")
	if code != 0 || errs != "" || out != text {
		t.Errorf("code %d, stdout %q, stderr %q", code, out, errs)
	}
	code, out, _ = run("export-bookmarks", "-opml")
	if code != 0 || !strings.HasPrefix(out, "<?xml") || !strings.Contains(out, `url="https://a.example/"`) {
		t.Errorf("code %d, stdout %q", code, out)
	}
}

func TestExportBookmarksWritesANewFileAndNeverReplaces(t *testing.T) {
	list := transferHome(t)
	put(t, list, "- [A](https://a.example/)\n")
	code, out, errs := run("export-bookmarks", "out.opml")
	if code != 0 || errs != "" || !strings.Contains(out, "wrote 1 bookmark to out.opml") || !strings.Contains(read("out.opml"), "a.example") {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errs)
	}
	put(t, "keep.md", "mine\n")
	code, _, errs = run("export-bookmarks", "keep.md")
	if code != ExitCantCreate || read("keep.md") != "mine\n" || !strings.Contains(errs, "keep.md") {
		t.Errorf("code %d, stderr %q", code, errs)
	}
}

func TestExportBookmarksExitCodes(t *testing.T) {
	list := transferHome(t)
	if code, _, _ := run("export-bookmarks"); code != ExitNoInput {
		t.Errorf("no bookmarks file: %d", code)
	}
	put(t, list, "")
	for name, c := range map[string]struct {
		args []string
		want int
	}{
		"two files":      {[]string{"export-bookmarks", "a.md", "b.md"}, ExitUsage},
		"empty name":     {[]string{"export-bookmarks", ""}, ExitUsage},
		"extension":      {[]string{"export-bookmarks", "a.txt"}, ExitUsage},
		"opml and file":  {[]string{"export-bookmarks", "-opml", "a.opml"}, ExitUsage},
		"missing folder": {[]string{"export-bookmarks", "no/a.md"}, ExitCantCreate},
	} {
		if code, _, errs := run(c.args...); code != c.want {
			t.Errorf("%s: code %d (want %d), %q", name, code, c.want, errs)
		}
	}
}

func TestAnUnreadableBookmarksFileIsNotAnInternalError(t *testing.T) {
	list := transferHome(t)
	os.MkdirAll(list, 0o700) // a folder where the file goes
	put(t, "in.md", "- [A](https://a.example/)\n")
	for _, args := range [][]string{{"import-bookmarks", "in.md"}, {"export-bookmarks"}} {
		if code, _, errs := run(args...); code != ExitNoInput {
			t.Errorf("%q: exit %d, %q", args, code, errs)
		}
	}
}
