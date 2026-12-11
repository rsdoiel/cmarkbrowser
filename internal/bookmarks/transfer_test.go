package bookmarks

import (
	"errors"
	"strings"
	"testing"
)

func marks(t *testing.T, src []byte) string {
	t.Helper()
	var out []string
	for _, b := range Parse(src).Bookmarks() {
		out = append(out, strings.Join(append(append([]string{}, b.Folder...), b.Title), "/")+" "+b.Address+" "+b.Date)
	}
	return strings.Join(out, "\n")
}

func ol(body string) []byte { return []byte(bb(body)) }

func TestFormatOfGoesByTheExtension(t *testing.T) {
	for path, want := range map[string]Format{"a.md": FormatMarkdown, "A.MARKDOWN": FormatMarkdown, "x/y.OpmL": FormatOPML} {
		if got, err := FormatOf(path); err != nil || got != want {
			t.Errorf("%s: %v, %v", path, got, err)
		}
	}
	for _, path := range []string{"a.txt", "a", "opml", "-"} {
		if _, err := FormatOf(path); !errors.Is(err, ErrFormat) {
			t.Errorf("%s: %v", path, err)
		}
	}
}

func TestImportFromOPMLAddsFoldersAndDatesAndMakesTheFile(t *testing.T) {
	src := ol(dir("Tools", dir("Go", mark("A", "https://a.example/"))) + mark("B &amp; [c]", "https://b.example/"))
	r, err := Import(nil, src, FormatOPML)
	if err != nil || r.Added != 2 || r.Duplicate != 0 || r.Skipped != 0 {
		t.Fatalf("%+v, %v", r, err)
	}
	got := marks(t, r.Data)
	for _, want := range []string{"Tools/Go/A https://a.example/ 2026-12-01", "B & [c] https://b.example/ 2026-12-01"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in %q", want, got)
		}
	}
	if !strings.HasPrefix(string(r.Data), "# Bookmarks\n") {
		t.Errorf("no heading: %q", r.Data)
	}
}

func TestImportOnlyAddsAndSkipsAnAddressAlreadyAnywhere(t *testing.T) {
	list := []byte("# Mine\n\nA note.\n\n- [kept](https://a.example/) (2026-01-01)\n")
	src := ol(dir("Other", mark("new title", "https://a.example/")) + mark("B", "https://b.example/") + mark("B again", "https://b.example/"))
	r, err := Import(list, src, FormatOPML)
	if err != nil || r.Added != 1 || r.Duplicate != 2 {
		t.Fatalf("%+v, %v", r, err)
	}
	if !strings.HasPrefix(string(r.Data), string(list)) {
		t.Errorf("what was there changed: %q", r.Data)
	}
	again, err := Import(r.Data, src, FormatOPML)
	if err != nil || again.Added != 0 || again.Duplicate != 3 || string(again.Data) != string(r.Data) {
		t.Errorf("%+v, %v", again, err)
	}
}

func TestImportReadsHTMLURLWhenThereIsNoURLAndCountsWhatItSkips(t *testing.T) {
	src := ol(`<outline text="Feed" type="rss" xmlUrl="https://f.example/rss" htmlUrl="https://f.example/"/>` +
		`<outline text="Both" url="https://u.example/" htmlUrl="https://h.example/"/>` +
		`<outline text="Only feed" type="rss" xmlUrl="https://g.example/rss"/>` +
		`<outline text="File" url="file:///etc/passwd"/>` +
		`<outline text="-"/>`)
	r, err := Import(nil, src, FormatOPML)
	got := marks(t, r.Data)
	if err != nil || r.Added != 2 || r.Skipped != 2 || !strings.Contains(got, "Feed https://f.example/") ||
		!strings.Contains(got, "https://u.example/") || strings.Contains(got, "h.example") {
		t.Errorf("%+v, %v, %q", r, err, got)
	}
}

// htmlUrl is for import only: sync reads BonBon's file as before.
func TestSyncStillDoesNotReadHTMLURL(t *testing.T) {
	o := outline(t, bb(`<outline text="Feed" htmlUrl="https://f.example/"/>`))
	if n := len(o.Bookmarks()); n != 0 {
		t.Errorf("%d bookmarks", n)
	}
}

func TestImportFromMarkdownKeepsFoldersAndDates(t *testing.T) {
	src := []byte("- Tools\n  - [A](https://a.example/) (2026-05-06)\n- [mail](mailto:me@example.org)\n- [rel](page.md)\n")
	r, err := Import([]byte(""), src, FormatMarkdown)
	if err != nil || r.Added != 1 || r.Skipped != 2 || marks(t, r.Data) != "Tools/A https://a.example/ 2026-05-06" {
		t.Errorf("%+v, %v, %q", r, err, r.Data)
	}
}

func TestImportRefusesWhatItCannotRead(t *testing.T) {
	for name, c := range map[string]struct {
		src    string
		format Format
	}{
		"not XML":     {"- [A](https://a.example/)\n", FormatOPML},
		"not OPML":    {"<html><body/></html>", FormatOPML},
		"binary":      {"a\x00b", FormatMarkdown},
		"not UTF-8":   {"\xff\xfe- x", FormatMarkdown},
		"half a file": {"<opml version=\"2.0\"><body>", FormatOPML},
	} {
		if r, err := Import(nil, []byte(c.src), c.format); err == nil || r.Data != nil {
			t.Errorf("%s: %+v, %v", name, r, err)
		}
	}
}

func TestExportToMarkdownIsTheFileAsItIs(t *testing.T) {
	list := []byte("# Mine\n\nA note.\n\n- [a](https://a.example/)\n")
	got, err := Export(list, FormatMarkdown)
	if err != nil || string(got) != string(list) {
		t.Errorf("%q, %v", got, err)
	}
}

func TestExportToOPMLKeepsOrderFoldersDatesAndEscapes(t *testing.T) {
	list := []byte("- [z \\<&\\> \"q\"](https://z.example/?a=1&b=2) (2026-05-06)\n- Tools\n  - Go\n    - [a](https://a.example/)\n- [m](https://m.example/)\n- Tools\n  - [t](https://t.example/)\n")
	out, err := Export(list, FormatOPML)
	if err != nil {
		t.Fatal(err)
	}
	o := outline(t, string(out))
	if got := titles(o.Bookmarks()); strings.Count(string(out), `text="Tools"`) != 1 || len(o.Bookmarks()) != 4 {
		t.Errorf("%s\n%s", got, out)
	}
	back, err := Import(nil, out, FormatOPML)
	if err != nil || back.Added != 4 {
		t.Fatalf("%+v, %v", back, err)
	}
	for _, want := range []string{`z <&> "q" https://z.example/?a=1&b=2 2026-05-06`, "Tools/Go/a https://a.example/ ", "Tools/t https://t.example/ "} {
		if !strings.Contains(marks(t, back.Data), want) {
			t.Errorf("no %q in %q\n%s", want, marks(t, back.Data), out)
		}
	}
	if strings.Index(string(out), "z.example") > strings.Index(string(out), "a.example") {
		t.Errorf("order changed:\n%s", out)
	}
}

func TestExportOfAnEmptyListIsStillAnOutline(t *testing.T) {
	out, err := Export(nil, FormatOPML)
	if err != nil {
		t.Fatal(err)
	}
	if o := outline(t, string(out)); len(o.Bookmarks()) != 0 {
		t.Errorf("%s", out)
	}
}

// What is nested under a bookmark is its notes, not skipped bookmarks.
func TestImportDoesNotCountLinksInABookmarksNotes(t *testing.T) {
	src := []byte("- [A](https://a.example/)\n  - [see also](notes.md)\n  - more\n    - [mail](mailto:x@example.org)\n")
	r, err := Import(nil, src, FormatMarkdown)
	if err != nil || r.Added != 1 || r.Skipped != 0 {
		t.Errorf("%+v, %v", r, err)
	}
}

// An import that fails is not about BonBon's file.
func TestImportErrorDoesNotBlameBonBon(t *testing.T) {
	for _, src := range []string{"not xml", `<?xml version="1.0" encoding="shift_jis"?><opml><body/></opml>`, "<opml><body/></opml><opml/>", "<html><body/></html>", "<opml><head/></opml>"} {
		_, err := Import(nil, []byte(src), FormatOPML)
		if !errors.Is(err, ErrImportOPML) {
			t.Errorf("%q: got %v, want ErrImportOPML", src, err)
		}
		if err != nil && strings.Contains(err.Error(), "BonBon") {
			t.Errorf("%q: the message names BonBon: %v", src, err)
		}
	}
}

// The encodings the opml module reads are imported.
func TestImportOPMLEncodings(t *testing.T) {
	for label, title := range map[string][2]string{
		"ISO-8859-1":   {"Caf\xe9", "Café"},
		"windows-1252": {"\x93Caf\xe9\x94", "\u201cCafé\u201d"},
		"us-ascii":     {"Cafe", "Cafe"},
	} {
		src := `<?xml version="1.0" encoding="` + label + `"?><opml version="2.0"><head/><body><outline text="` +
			title[0] + `" url="https://example.org/a.md"/></body></opml>`
		r, err := Import(nil, []byte(src), FormatOPML)
		if err != nil || r.Added != 1 {
			t.Errorf("%s: added %d, %v", label, r.Added, err)
			continue
		}
		if got := Parse(r.Data).Bookmarks()[0].Title; got != title[1] {
			t.Errorf("%s: title %q, want %q", label, got, title[1])
		}
	}
}
