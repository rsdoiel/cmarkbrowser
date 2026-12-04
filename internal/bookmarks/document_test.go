package bookmarks

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

// list is one line per bookmark: folder path | title | address | date.
func list(d *Document) string {
	var sb strings.Builder
	for _, b := range d.Bookmarks() {
		fmt.Fprintf(&sb, "%s|%s|%s|%s\n", strings.Join(b.Folder, "/"), b.Title, b.Address, b.Date)
	}
	return sb.String()
}

func read(t *testing.T, src, want string) {
	t.Helper()
	if got := list(Parse([]byte(src))); got != want {
		t.Errorf("of\n%q\ngot:\n%swant:\n%s", src, got, want)
	}
}

func edit(t *testing.T, src string, c Changes, want string) {
	t.Helper()
	got, err := Parse([]byte(src)).Apply(c)
	if err != nil {
		t.Fatalf("of %q: %s", src, err)
	}
	if string(got) != want {
		t.Errorf("of\n%q\ngot:\n%q\nwant:\n%q", src, got, want)
	}
}

func at(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 12, 0, 0, 0, time.UTC) }

func TestTheAuthorsFile(t *testing.T) {
	src, err := os.ReadFile("testdata/bookmarks.md")
	if err != nil {
		t.Fatal(err)
	}
	read(t, string(src), `|Natural Language as programming language|https://rsdoiel.github.io/blog/2026/06/30/natural_language_programming.md|2026-11-19
|Software Tools, Getting Started|https://rsdoiel.github.io/blog/2020/09/29/Software-Tools-1.md|2026-11-19
|https://shared.frankmcpherson.net/markdown/Daynotes.md|https://shared.frankmcpherson.net/markdown/Daynotes.md|2026-11-20
|allerleidabei|https://www.allerleidabei.de/index.md|2026-11-20
|Chris Brooks|https://chrisbrooks.org/markdown/index.md|2026-11-20
|Leo LaPorte|https://leo.fm/index.md|
`)
	if got := Parse(src).Bookmarks(); len(got) == 0 || got[0].Line != 3 {
		t.Errorf("the first bookmark is not on line 3: %v", got)
	}
}

const nested = `# Reading

See [prose](https://prose.example/) and <https://angle.example/>.

- [Top](https://top.example/) (2026-01-02) with a note
  - [a note under it](https://note.example/)
- Tools
  - [One](https://one.example/)
  - **Deep**
      - [Two](https://two.example/) (2026-01-03)
- An empty item
- see [later](https://later.example/)

## [A heading](https://heading.example/)

* [Star](https://star.example/)
1. [Numbered](https://numbered.example/)

> - [Quoted](https://quoted.example/)

~~~
- [In a fence](https://fence.example/)
~~~

    - [Indented code](https://indented.example/)

Text.

- [Relative](other.md)
- [Mail](mailto:a@b.example)
- [Local](file:///etc/passwd)
- ![Picture](https://picture.example/p.png)
- https://bare.example/
- <https://auto.example/x>
`

func TestWhatIsABookmarkAndWhatIsAFolder(t *testing.T) {
	read(t, nested, `|Top|https://top.example/|2026-01-02
Tools|One|https://one.example/|
Tools/Deep|Two|https://two.example/|2026-01-03
|Star|https://star.example/|
|Numbered|https://numbered.example/|
|Quoted|https://quoted.example/|
|https://auto.example/x|https://auto.example/x|
`)
}

func TestFrontMatterIsNotRead(t *testing.T) {
	read(t, "---\nlinks:\n- \"[no](https://no.example/)\"\n---\n\n- [yes](https://yes.example/)\n", "|yes|https://yes.example/|\n")
	read(t, "\ufeff- [bom](https://bom.example/)\n", "|bom|https://bom.example/|\n")
}

func TestTitlesAreTheTextAsShown(t *testing.T) {
	for src, want := range map[string]string{
		`Brackets \[in\] a title`:   "Brackets [in] a title",
		`Star \* under\_score`:      "Star * under_score",
		`A *word*  and  **two**`:    "A word and two",
		"Code `a ] [b` here":        "Code a ] [b here",
		`R&amp;D &#169;`:            "R&D ©",
		`R\&amp;D`:                  "R&amp;D",
		"Two\n  lines":              "Two lines",
		`Back\\slash`:               `Back\slash`,
		`![alt text](i.png) marked`: "alt text marked",
	} {
		read(t, "- ["+src+"](https://x.example/)\n", "|"+want+"|https://x.example/|\n")
	}
}

func TestWhatAddWritesReadsBack(t *testing.T) {
	for _, c := range []struct{ title, addr string }{
		{"Brackets [in] a title", "https://example.org/a"},
		{"Pipe | star * under_score `tick` <tag> &copy; ~x~", "https://example.org/c"},
		{"Parens (and) more", "https://example.org/wiki/Go_(language)"},
		{"Query", "https://example.org/q?a=1&b=2#frag"},
		{"Space", "https://example.org/a%20b"},
	} {
		read(t, Line(c.title, c.addr, "2026-11-19")+"\n", "|"+c.title+"|"+c.addr+"|2026-11-19\n")
	}
}

func TestAnAddressIsNormalizedAsMDoes(t *testing.T) {
	read(t, "- [s](<https://x.example/a b>)\n- [u](HTTPS://x.example/)\n", "|s|https://x.example/a%20b|\n|u|https://x.example/|\n")
}

func TestAnEditOfNothingGivesTheSameBytes(t *testing.T) {
	file, _ := os.ReadFile("testdata/bookmarks.md")
	for _, src := range []string{
		string(file), nested, "", "no newline", "- [a](https://a.example/)",
		strings.ReplaceAll(nested, "\n", "\r\n"),
		"\ufeff---\na: 1\n---\n- [a](https://a.example/)\n",
	} {
		edit(t, src, Changes{}, src)
	}
}

func TestRetitleChangesOnlyTheTitle(t *testing.T) {
	file, _ := os.ReadFile("testdata/bookmarks.md")
	edit(t, string(file), Changes{Retitle: map[int]string{5: "Leo [TWiT]"}},
		strings.Replace(string(file), "[Leo LaPorte]", `[Leo \[TWiT\]]`, 1))
	for _, c := range [][2]string{
		{"- [Old](https://x.example/ \"hover\") (2026-01-01) note\n  - child\n", "- [New](https://x.example/ \"hover\") (2026-01-01) note\n  - child\n"},
		{"* [Old `]`](<https://x.example/(1)>)", "* [New](<https://x.example/(1)>)"},
		{"- <https://x.example/> (2026-01-01)\n", "- [New](https://x.example/) (2026-01-01)\n"},
		{"- [Old][r] x\n\n[r]: https://x.example/\n", "- [New](https://x.example/) x\n\n[r]: https://x.example/\n"},
		{"- [r] x\n\n[r]: https://x.example/\n", "- [New](https://x.example/) x\n\n[r]: https://x.example/\n"},
		{"- [Old\n  title](https://x.example/)\n", "- [New](https://x.example/)\n"},
		{"- [Old](https://x.example/)\r\n- b\r\n", "- [New](https://x.example/)\r\n- b\r\n"},
		{"> - [Old](https://x.example/)\n", "> - [New](https://x.example/)\n"},
	} {
		edit(t, c[0], Changes{Retitle: map[int]string{0: "New"}}, c[1])
	}
}

func TestRetitleToTheSameTitleChangesNothing(t *testing.T) {
	src := "- [A  *word*](https://x.example/)\n"
	edit(t, src, Changes{Retitle: map[int]string{0: " A word "}}, src)
}

func TestDeleteRemovesALineThatIsOnlyLinkAndDate(t *testing.T) {
	file, _ := os.ReadFile("testdata/bookmarks.md")
	edit(t, string(file), Changes{Delete: []int{1, 5}}, strings.NewReplacer(
		"- [Software Tools, Getting Started](https://rsdoiel.github.io/blog/2020/09/29/Software-Tools-1.md) (2026-11-19)\n", "",
		"- [Leo LaPorte](https://leo.fm/index.md)\n", "").Replace(string(file)))
	for _, c := range [][2]string{
		{"- [a](https://a.example/) (2026-01-01)", ""},
		{"- [a](https://a.example/)\r\n- b\r\n", "- b\r\n"},
		{"- F\n  - [a](https://a.example/)  \n  - [b](https://b.example/)\n", "- F\n  - [b](https://b.example/)\n"},
		{"1. [a](https://a.example/) (2026-01-01 10:30)\n\nx\n", "\nx\n"},
		{"-\n  [a](https://a.example/)\n- b\n", "- b\n"},
	} {
		edit(t, c[0], Changes{Delete: []int{0}}, c[1])
	}
}

func TestDeleteKeepsANoteAndRemovesOnlyTheLink(t *testing.T) {
	for _, c := range [][2]string{
		{"- [Title](https://x.example/) (2026-01-01) the note\n", "- Title (2026-01-01) the note\n"},
		{"- [Title](https://x.example/) the note", "- Title the note"},
		{"- [Title](https://x.example/) (2026-01-01)\n  more of it\n", "- Title (2026-01-01)\n  more of it\n"},
		{"- [Title](https://x.example/) (2026-01-01)\n  - a note under it\n", "- Title (2026-01-01)\n- a note under it\n"},
		{"- [Title](https://x.example/)\n\n  A paragraph.\n", "- Title\n\n  A paragraph.\n"},
		{"- [A *b* \\_c](https://x.example/) n\n", "- A *b* \\_c n\n"},
		{"- <https://x.example/> n\n", "- https://x.example/ n\n"},
		{"- [1. First](https://x.example/) n\n", "- 1\\. First n\n"},
		{"- [# Hash](https://x.example/) n\n", "- \\# Hash n\n"},
		{"- [- dash](https://x.example/) n\n", "- \\- dash n\n"},
		{"- - [inner](https://x.example/)\n", "- - inner\n"},
		{"- [a](https://x.example/)\nlazy second line\n", "- a\nlazy second line\n"},
	} {
		edit(t, c[0], Changes{Delete: []int{0}}, c[1])
	}
}

// A deleted bookmark's sublist moves up one level, so that what is left of the
// bookmark is not read as a folder (DR-0008, amended 2026-12-03).
func TestDeletingABookmarkOutdentsItsSublist(t *testing.T) {
	for _, c := range [][2]string{
		{"- [a](https://a.example/) (2026-01-01)\n  - one\n    - two\n  - three\n- z\n",
			"- a (2026-01-01)\n- one\n  - two\n- three\n- z\n"},
		{"- F\n  - [a](https://a.example/)\n    * one\n      more of one\n\n      and more\n  - z\n",
			"- F\n  - a\n  * one\n    more of one\n\n    and more\n  - z\n"},
		{"1. [a](https://a.example/)\n   - one", "1. a\n- one"},
		{"- [a](https://a.example/)\r\n  - one\r\n", "- a\r\n- one\r\n"},
		{"- [a](https://a.example/)\n\t- one\n\t\t- two\n", "- a\n- one\n\t- two\n"},
		{"> - [a](https://a.example/)\n>   - one\n>\n>     text\n", "> - a\n> - one\n>\n>   text\n"},
		{"- - [a](https://a.example/)\n    - one\n", "- - a\n  - one\n"},
		// other nested lines stay where they are
		{"- [a](https://a.example/)\n\n  A paragraph.\n\n  - one\n", "- a\n\n  A paragraph.\n\n- one\n"},
		{"- [a](https://a.example/)\n  - one\n\nAfter.\n", "- a\n- one\n\nAfter.\n"},
		{"- [a](https://a.example/)\n  - ```\n    code\n      indented\n    ```\n", "- a\n- ```\n  code\n    indented\n  ```\n"},
	} {
		edit(t, c[0], Changes{Delete: []int{0}}, c[1])
	}
}

// A link note that moves up becomes a bookmark where the deleted one was.
func TestAnOutdentedLinkBecomesABookmark(t *testing.T) {
	src := "- F\n  - [Code](https://c.example/)\n    - [Issues](https://i.example/)\n      - [deeper](https://d.example/)\n    - Sub\n      - [S](https://s.example/)\n"
	want := "- F\n  - Code\n  - [Issues](https://i.example/)\n    - [deeper](https://d.example/)\n  - Sub\n    - [S](https://s.example/)\n"
	edit(t, src, Changes{Delete: []int{0}}, want)
	read(t, want, "F|Issues|https://i.example/|\nF/Sub|S|https://s.example/|\n")
	// with other changes in the same folder
	c := one("F")
	c.Delete = []int{0}
	edit(t, src, c, want+"  - "+n+"\n")
}

// What cannot be moved up and would still change other bookmarks is refused,
// not written.
func TestAnEditThatWouldChangeOtherBookmarksIsRefused(t *testing.T) {
	for name, c := range map[string]struct {
		src string
		c   Changes
	}{
		"quoted notes become bookmarks": {"- [a](https://a.example/)\n\n  > - [n](https://n.example/)\n", Changes{Delete: []int{0}}},
		"added inside a fence":          {"~~~\nopen\n", Changes{Add: []Entry{{Title: "a", Address: "https://a.example/"}}}},
		"added inside a comment":        {"<!--\nopen\n", Changes{Add: []Entry{{Title: "a", Address: "https://a.example/"}}}},
	} {
		got, err := Parse([]byte(c.src)).Apply(c.c)
		if !errors.Is(err, ErrEdit) || got != nil {
			t.Errorf("%s: %q, %v; want ErrEdit", name, got, err)
		}
	}
}

func TestAddAtTheTopLevelGoesToTheEndOldestFirst(t *testing.T) {
	add := Changes{Add: []Entry{
		{Title: "New", Address: "https://new.example/", Created: at(2026, 3, 2)},
		{Title: "Old", Address: "https://old.example/", Created: at(2025, 1, 9)},
		{Title: "", Address: "https://undated.example/"},
	}}
	lines := "- [https://undated.example/](https://undated.example/)\n- [Old](https://old.example/) (2025-01-09)\n- [New](https://new.example/) (2026-03-02)\n"
	edit(t, "# B\n\n- [a](https://a.example/)\n", add, "# B\n\n- [a](https://a.example/)\n"+lines)
	edit(t, "# B\n\n- [a](https://a.example/)", add, "# B\n\n- [a](https://a.example/)\n"+lines)
	edit(t, "# B\r\n", add, "# B\r\n"+strings.ReplaceAll(lines, "\n", "\r\n"))
	edit(t, "", add, "# Bookmarks\n\n"+lines)
}

func one(folder ...string) Changes {
	return Changes{Add: []Entry{{Folder: folder, Title: "n", Address: "https://n.example/", Created: at(2026, 1, 1)}}}
}

const n = "[n](https://n.example/) (2026-01-01)"

func TestAddGoesToTheEndOfItsFolder(t *testing.T) {
	for _, c := range []struct {
		src    string
		folder []string
		want   string
	}{
		{"- F\n  - [a](https://a.example/)\n- [z](https://z.example/)\n", []string{"F"},
			"- F\n  - [a](https://a.example/)\n  - " + n + "\n- [z](https://z.example/)\n"},
		{"- F\n    * [a](https://a.example/)\n      - a note\n\nProse.\n", []string{"F"},
			"- F\n    * [a](https://a.example/)\n      - a note\n    * " + n + "\n\nProse.\n"},
		{"- F\n\t- [a](https://a.example/)", []string{"F"}, "- F\n\t- [a](https://a.example/)\n\t- " + n},
		{"- F\r\n  - [a](https://a.example/)\r\n", []string{"F"}, "- F\r\n  - [a](https://a.example/)\r\n  - " + n + "\r\n"},
		{"- F\n  - G\n    - [a](https://a.example/)\n  - [b](https://b.example/)\n", []string{"F", "G"},
			"- F\n  - G\n    - [a](https://a.example/)\n    - " + n + "\n  - [b](https://b.example/)\n"},
		{"> - F\n>   - [a](https://a.example/)\n", []string{"F"}, "> - F\n>   - [a](https://a.example/)\n>   - " + n + "\n"},
		{"1. F\n   1. [a](https://a.example/)\n", []string{"F"}, "1. F\n   1. [a](https://a.example/)\n   2. " + n + "\n"},
		// a folder that was emptied is used again
		{"- F\n- [a](https://a.example/)\n", []string{"F"}, "- F\n  - " + n + "\n- [a](https://a.example/)\n"},
		{"10. F\n", []string{"F"}, "10. F\n    - " + n + "\n"},
		// front matter is not a place for a folder
		{"---\nt:\n- F\n---\n", []string{"F"}, "---\nt:\n- F\n---\n- F\n  - " + n + "\n"},
	} {
		got, err := Parse([]byte(c.src)).Apply(one(c.folder...))
		if err != nil {
			t.Errorf("%q: %s", c.src, err)
		} else if string(got) != c.want {
			t.Errorf("of\n%q\ngot:\n%q\nwant:\n%q", c.src, got, c.want)
		}
	}
}

func TestAFolderIsMadeWhenItsFirstBookmarkNeedsIt(t *testing.T) {
	edit(t, "- [a](https://a.example/)\n", one("New *one*"),
		"- [a](https://a.example/)\n- New \\*one\\*\n  - "+n+"\n")
	edit(t, "- F\n  - [a](https://a.example/)\n", one("F", "G", "1. H"),
		"- F\n  - [a](https://a.example/)\n  - G\n    - 1\\. H\n      - "+n+"\n")
	edit(t, "", one("F"), "# Bookmarks\n\n- F\n  - "+n+"\n")
	two := Changes{Add: []Entry{
		{Folder: []string{"F"}, Title: "b", Address: "https://b.example/", Created: at(2026, 2, 1)},
		{Title: "top", Address: "https://top.example/", Created: at(2026, 1, 15)},
		{Folder: []string{"F"}, Title: "a", Address: "https://a.example/", Created: at(2026, 1, 1)},
	}}
	edit(t, "x\n", two, "x\n- F\n  - [a](https://a.example/) (2026-01-01)\n  - [b](https://b.example/) (2026-02-01)\n- [top](https://top.example/) (2026-01-15)\n")
}

func TestSeveralChangesAtOnce(t *testing.T) {
	src := "- F\n  - [a](https://a.example/)\n  - [b](https://b.example/)\n- [c](https://c.example/) note\n"
	c := one("F")
	c.Delete = []int{1, 2}
	c.Retitle = map[int]string{0: "A"}
	edit(t, src, c, "- F\n  - [A](https://a.example/)\n  - "+n+"\n- c note\n")
	// the last bookmark of a folder is replaced by another
	c = one("F")
	c.Delete = []int{0}
	edit(t, "- F\n  - [a](https://a.example/)\n", c, "- F\n  - "+n+"\n")
}

func TestApplyRefusesBadChanges(t *testing.T) {
	d := Parse([]byte("- [a](https://a.example/)\n"))
	for name, c := range map[string]Changes{
		"no such bookmark to delete":  {Delete: []int{1}},
		"no such bookmark to retitle": {Retitle: map[int]string{-1: "x"}},
		"delete and retitle":          {Delete: []int{0}, Retitle: map[int]string{0: "x"}},
		"empty folder name":           one(" "),
	} {
		if got, err := d.Apply(c); !errors.Is(err, ErrEdit) || got != nil {
			t.Errorf("%s: %q, %v", name, got, err)
		}
	}
	_, err := d.Apply(Changes{Add: []Entry{{Title: "x", Address: "file:///x"}}})
	if !errors.Is(err, ErrNotWeb) {
		t.Errorf("a file address: %v", err)
	}
}

// An item that opens with a link definition has its text after something that
// is not its marker: it is left alone rather than edited from the wrong place.
func TestAnItemWhoseMarkerCannotBeFoundIsLeftAlone(t *testing.T) {
	read(t, "- [r]: https://r.example/\n  [a](https://a.example/)\n- [b](https://b.example/)\n", "|b|https://b.example/|\n")
}
