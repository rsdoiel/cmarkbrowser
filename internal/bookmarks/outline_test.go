package bookmarks

import (
	"errors"
	"os"
	"strings"
	"testing"
)

// bb wraps outline elements as a BonBon file.
func bb(body string) string {
	return `<?xml version="1.0"?>
<opml version="2.0"><head><title>Bookmarks</title><expansionState>1</expansionState><lastCursor>3</lastCursor></head><body>` + body + `</body></opml>`
}

// mark is one bookmark headline.
func mark(title, addr string) string {
	return `<outline text="` + title + `" url="` + addr + `" type="bookmark" icon="bookmark" created="Tue, 01 Dec 2026 15:16:53 GMT"/>`
}

func dir(name string, kids ...string) string {
	return `<outline text="` + name + `">` + strings.Join(kids, "") + `</outline>`
}

func outline(t *testing.T, src string) *Outline {
	t.Helper()
	o, err := ReadOutline([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	return o
}

// titles is "folder|title|address" for each bookmark.
func titles(l []Bookmark) string {
	var out []string
	for _, b := range l {
		out = append(out, strings.Join(b.Folder, "/")+"|"+b.Title+"|"+b.Address)
	}
	return strings.Join(out, "\n")
}

func same_(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestWhatIsABonBonBookmark(t *testing.T) {
	o := outline(t, bb(mark(" A  &amp; B ", "https://a.example/x y")+
		`<outline text="-"/>`+dir("Empty")+
		dir("Bar", mark("", "https://b.example/"), dir("Deep", mark("C", "https://c.example/")))+
		mark("Local", "file:///etc/passwd")+
		`<outline text="Both" url="https://both.example/">`+mark("D", "https://d.example/")+`</outline>`))
	same_(t, titles(o.Bookmarks()), `|A & B|https://a.example/x%20y
Bar|https://b.example/|https://b.example/
Bar/Deep|C|https://c.example/
Both|D|https://d.example/`)
}

func TestWhatCannotBeReadStops(t *testing.T) {
	for _, src := range []string{"", "not xml", "<html></html>", `<opml version="2.0"><head/></opml>`, bb(mark("A", "https://a.example/"))[:150]} {
		if _, err := ReadOutline([]byte(src)); !errors.Is(err, ErrOutline) {
			t.Errorf("of %q: %v", src, err)
		}
	}
}

func TestAnOutlineEditOfNothingGivesTheSameBytes(t *testing.T) {
	src := bb(mark("A", "https://a.example/"))
	got, err := outline(t, src).Apply(Changes{})
	if err != nil || string(got) != src {
		t.Errorf("%v %q", err, got)
	}
}

func TestAnOutlineEditKeepsWhatItDoesNotName(t *testing.T) {
	src := bb(`<outline text="A" url="https://a.example/" made="&quot;x&quot; &amp; &lt;y>"/><outline text="-"/>` +
		dir("Bar", mark("B", "https://b.example/")) + mark("C", "https://c.example/"))
	got, err := outline(t, src).Apply(Changes{Retitle: map[int]string{0: "New <&>"}, Delete: []int{2}})
	if err != nil {
		t.Fatal(err)
	}
	s := string(got)
	for _, want := range []string{`made="&#34;x&#34; &amp; &lt;y&gt;"`, `text="-"`, `text="Bar"`, "<expansionState>1</expansionState>", `text="New &lt;&amp;&gt;"`} {
		if !strings.Contains(s, want) {
			t.Errorf("no %s in\n%s", want, s)
		}
	}
	same_(t, titles(outline(t, s).Bookmarks()), "|New <&>|https://a.example/\nBar|B|https://b.example/")
}

func TestOutlineAdditions(t *testing.T) {
	src := bb(mark("Old", "https://old.example/") + dir("Bar", mark("B", "https://b.example/")))
	got, err := outline(t, src).Apply(Changes{Add: []Entry{
		{Title: "Newer", Address: "https://n2.example/", Created: at(2026, 3, 1)},
		{Title: "Older", Address: "https://n1.example/", Created: at(2026, 1, 1)},
		{Folder: []string{"Bar"}, Title: "F2", Address: "https://f2.example/", Created: at(2026, 3, 1)},
		{Folder: []string{"Bar"}, Title: "F1", Address: "https://f1.example/", Created: at(2026, 1, 1)},
		{Folder: []string{"Bar", "Made"}, Title: "M", Address: "https://m.example/", Created: at(2026, 4, 1)},
	}})
	if err != nil {
		t.Fatal(err)
	}
	same_(t, titles(outline(t, string(got)).Bookmarks()), `|Newer|https://n2.example/
|Older|https://n1.example/
|Old|https://old.example/
Bar|B|https://b.example/
Bar|F1|https://f1.example/
Bar|F2|https://f2.example/
Bar/Made|M|https://m.example/`)
	for _, want := range []string{`url="https://n1.example/"`, `type="bookmark"`, `icon="bookmark"`, `created="Thu, 01 Jan 2026 12:00:00 GMT"`} {
		if !strings.Contains(string(got), want) {
			t.Errorf("no %s in\n%s", want, got)
		}
	}
}

func TestAnEditThatWouldLoseSomethingElseIsRefused(t *testing.T) {
	for _, extra := range []string{"<made>1</made>", "<windowTop>0</windowTop>"} {
		src := strings.Replace(bb(mark("A", "https://a.example/")), "<title>", extra+"<title>", 1)
		got, err := outline(t, src).Apply(Changes{Delete: []int{0}})
		if !errors.Is(err, ErrEdit) || got != nil {
			t.Errorf("%s: %v %s", extra, err, got)
		}
	}
}

func TestTheAuthorsOutline(t *testing.T) {
	src, err := os.ReadFile("testdata/bookmarks.opml")
	if err != nil {
		t.Fatal(err)
	}
	o := outline(t, string(src))
	if n := len(o.Bookmarks()); n != 15 {
		t.Errorf("%d bookmarks", n)
	}
	got, err := o.Apply(Changes{Delete: []int{0}})
	if err != nil || len(outline(t, string(got)).Bookmarks()) != 14 {
		t.Errorf("%v", err)
	}
}

// BonBon writes an empty <expansionState> when nothing is expanded, and the
// OPML library leaves it out. An empty head element holds nothing to lose.
func TestAnEmptyHeadElementDoesNotStopAnEdit(t *testing.T) {
	file := func(head string) []byte {
		return []byte(`<?xml version="1.0"?>
<opml version="2.0">
	<head>
		<title>Bookmarks</title>
		` + head + `
		<lastCursor>0</lastCursor>
		</head>
	<body>
		<outline text="A" url="https://a.example/" type="bookmark"/>
		</body>
	</opml>
`)
	}
	for _, head := range []string{`<expansionState></expansionState>`, "<expansionState> </expansionState>", `<expansionState/>`, `<ownerName></ownerName>`} {
		o, err := ReadOutline(file(head))
		if err != nil {
			t.Fatal(err)
		}
		out, err := o.Apply(Changes{Add: []Entry{{Title: "B", Address: "https://b.example/"}}})
		if err != nil || !strings.Contains(string(out), "b.example") {
			t.Errorf("%s: %v\n%s", head, err, out)
		}
	}
	// what holds something is still never lost
	for _, head := range []string{`<mine>kept</mine>`, `<mine flag="x"></mine>`, `<mine><inner/></mine>`} {
		o, err := ReadOutline(file(head))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := o.Apply(Changes{Add: []Entry{{Title: "B", Address: "https://b.example/"}}}); err == nil {
			t.Errorf("%s: lost without a word", head)
		}
	}
}

// BonBon's file in the encodings the opml module reads is read and edited; what
// is written is UTF-8 and keeps the titles (so nothing counts as lost).
func TestOutlineEncodings(t *testing.T) {
	for label, title := range map[string][2]string{
		"ISO-8859-1":   {"Caf\xe9", "Café"},
		"windows-1252": {"\x93Caf\xe9\x94", "“Café”"},
		"us-ascii":     {"Cafe", "Cafe"},
	} {
		src := `<?xml version="1.0" encoding="` + label + `"?><opml version="2.0"><head><title>t</title></head><body><outline text="` +
			title[0] + `" type="link" url="https://example.org/a.md"/></body></opml>`
		o, err := ReadOutline([]byte(src))
		if err != nil {
			t.Errorf("%s: %v", label, err)
			continue
		}
		out, err := o.Apply(Changes{Add: []Entry{{Title: "New", Address: "https://example.org/b.md"}}})
		if err != nil {
			t.Errorf("%s: apply: %v", label, err)
			continue
		}
		again, err := ReadOutline(out)
		if err != nil || len(again.Bookmarks()) != 2 || !strings.Contains(string(out), title[1]) || !strings.Contains(string(out), `encoding="UTF-8"`) {
			t.Errorf("%s: %v\n%s", label, err, out)
		}
	}
}
