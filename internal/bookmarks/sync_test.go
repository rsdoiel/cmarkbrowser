package bookmarks

import (
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"
)

var now = at(2026, 12, 4)

// show is one sorted line per change.
func show(p *Plan) string {
	var out []string
	for _, c := range p.Changes {
		s := map[Side]string{Markdown: "md", BonBon: "bb"}[c.Side] + " " + map[Op]string{OpAdd: "add", OpRetitle: "retitle", OpDelete: "delete"}[c.Op]
		s += " " + strings.Join(c.Folder, "/") + "|" + c.Title + "|" + strings.TrimSuffix(strings.TrimPrefix(c.Address, "https://"), ".example/")
		if c.Was != "" {
			s += " was " + c.Was
		}
		s += map[Why]string{TitleConflict: " conflict", EditWon: " edit-won"}[c.Why]
		if c.Moved {
			s += " moved"
		}
		out = append(out, s)
	}
	sort.Strings(out)
	return strings.Join(out, "\n")
}

func compare(t *testing.T, md, ol string, last *Snapshot, restore bool) *Plan {
	t.Helper()
	p, err := Compare([]byte(md), []byte(ol), last, now, restore)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// settled checks that applying a plan and planning again finds nothing.
func settled(t *testing.T, p *Plan) {
	t.Helper()
	again := compare(t, string(p.Markdown), string(p.BonBon), &p.Snapshot, false)
	if len(again.Changes) != 0 || again.Overwritten || string(again.Markdown) != string(p.Markdown) || string(again.BonBon) != string(p.BonBon) {
		t.Errorf("a second sync finds:\n%s\noverwritten %v", show(again), again.Overwritten)
	}
}

// snap is a snapshot of bookmarks given as "folder|title|name".
func snap(lines ...string) *Snapshot {
	s := &Snapshot{}
	for _, l := range lines {
		f := strings.Split(l, "|")
		k := Known{Title: f[1], Address: "https://" + f[2] + ".example/"}
		if f[0] != "" {
			k.Folder = strings.Split(f[0], "/")
		}
		s.Entries = append(s.Entries, k)
	}
	return s
}

func md(title, name string) string { return fmt.Sprintf("- [%s](https://%s.example/)\n", title, name) }
func om(title, name string) string { return mark(title, "https://"+name+".example/") }

func TestSyncRules(t *testing.T) {
	for _, c := range []struct {
		name, md, bb string
		last         *Snapshot
		want         string
	}{
		{"no snapshot combines", md("A", "a"), om("B", "b"), nil, "bb add |A|a\nmd add |B|b"},
		{"nothing to do", md("A", "a"), om("A", "a"), snap("|A|a"), ""},
		{"added on a side", md("A", "a") + md("N", "n"), om("A", "a"), snap("|A|a"), "bb add |N|n"},
		{"deleted in markdown", md("A", "a"), om("A", "a") + om("B", "b"), snap("|A|a", "|B|b"), "bb delete |B|b"},
		{"deleted in BonBon", md("A", "a") + md("B", "b"), om("A", "a"), snap("|A|a", "|B|b"), "md delete |B|b"},
		{"gone from both", md("A", "a"), om("A", "a"), snap("|A|a", "|B|b"), ""},
		{"renamed in markdown", md("A2", "a"), om("A", "a"), snap("|A|a"), "bb retitle |A2|a was A"},
		{"renamed in BonBon", md("A", "a"), om("A2", "a"), snap("|A|a"), "md retitle |A2|a was A"},
		{"renamed alike", md("A2", "a"), om("A2", "a"), snap("|A|a"), ""},
		{"renamed apart", md("M", "a"), om("B", "a"), snap("|A|a"), "md retitle |B|a was M conflict"},
		{"first sync titles differ", md("M", "a"), om("B", "a"), nil, "md retitle |B|a was M conflict"},
		{"escapes and spaces are no edit", md(`A  \*b\*`, "a"), om("A *b*", "a"), snap("|A *b*|a"), ""},
		{"an edit beats a deletion in markdown", "", om("A2", "a"), snap("|A|a"), "md add |A2|a edit-won"},
		{"an edit beats a deletion in BonBon", md("A2", "a"), "", snap("|A|a"), "bb add |A2|a edit-won"},
		{"a move", "- F\n  " + md("A", "a"), om("A", "a"), snap("|A|a"), "bb add F|A|a\nbb delete |A|a"},
		{"a move with a rename", "- F\n  " + md("A", "a"), om("A2", "a"), snap("|A|a"), "bb add F|A|a moved\nmd add |A2|a edit-won moved"},
		{"a second copy is left", md("A", "a") + md("Again", "a"), om("A", "a") + om("Other", "a"), nil, ""},
		{"a second copy is not copied", md("A", "a") + md("Again", "a"), "", nil, "bb add |A|a"},
		{"a deletion takes every copy", md("A", "a") + md("Again", "a"), "", snap("|A|a"), "md delete |Again|a\nmd delete |A|a"},
		{"folders are apart", md("A", "a"), dir("F", om("A", "a")), nil, "bb add |A|a\nmd add F|A|a"},
		{"separators and empty folders", "- Empty\n", `<outline text="-"/>` + dir("Void"), nil, ""},
		{"a deletion brings up a sublist", md("A", "a") + "  " + md("N", "n"), "", snap("|A|a"), "bb add |N|n\nmd delete |A|a"},
		{"what comes up may itself be deleted", md("A", "a") + "  " + md("N", "n"), "", snap("|A|a", "|N|n"), "md delete |A|a\nmd delete |N|n"},
		{"what comes up keeps BonBon's", md("A", "a") + "  " + md("N", "n"), om("N", "n"), snap("|A|a", "|N|n"), "md delete |A|a"},
		{"a url folder left empty is a bookmark", "- Both\n  " + md("D", "d"), `<outline text="Both" url="https://both.example/">` + om("D", "d") + `</outline>`, nil, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := compare(t, c.md, bb(c.bb), c.last, false)
			same_(t, show(p), c.want)
			settled(t, p)
		})
	}
}

func TestAURLFolderLeftEmptyBecomesABookmark(t *testing.T) {
	p := compare(t, "- Both\n", bb(`<outline text="Both" url="https://both.example/">`+om("D", "d")+`</outline>`), snap("Both|D|d"), false)
	same_(t, show(p), "bb delete Both|D|d\nmd add |Both|both")
	settled(t, p)
}

func TestNothingToDoLeavesBothFilesAsTheyWere(t *testing.T) {
	m, o := "# B\n\n"+md("A", "a"), bb(om("A", "a"))
	p := compare(t, m, o, snap("|A|a"), false)
	if string(p.Markdown) != m || string(p.BonBon) != o {
		t.Errorf("changed:\n%s\n%s", p.Markdown, p.BonBon)
	}
}

func TestDatesGoWithANewBookmarkOnly(t *testing.T) {
	p := compare(t, "- [M](https://m.example/) (2026-01-02)\n- [N](https://n.example/)\n", bb(om("B", "b")), nil, false)
	for _, want := range []string{`created="Fri, 02 Jan 2026 12:00:00 GMT"`, `created="Fri, 04 Dec 2026 12:00:00 GMT"`} {
		if !strings.Contains(string(p.BonBon), want) {
			t.Errorf("no %s in\n%s", want, p.BonBon)
		}
	}
	if !strings.Contains(string(p.Markdown), "- [N](https://n.example/)\n- [B](https://b.example/) (2026-12-01)\n") {
		t.Errorf("markdown:\n%s", p.Markdown)
	}
}

func TestBonBonSavedOverTheLastSync(t *testing.T) {
	first := compare(t, md("M", "m")+md("N", "n"), bb(om("B", "b")), nil, false)
	over := bb(om("B", "b"))
	p := compare(t, string(first.Markdown), over, &first.Snapshot, false)
	if !p.Overwritten {
		t.Error("not noticed")
	}
	same_(t, show(p), "md delete |M|m\nmd delete |N|n")
	r := compare(t, string(first.Markdown), over, &first.Snapshot, true)
	if !r.Overwritten {
		t.Error("not noticed when restoring")
	}
	same_(t, show(r), "bb add |M|m\nbb add |N|n")
	settled(t, r)
	// one of them left is an ordinary deletion
	one := compare(t, string(first.Markdown), bb(om("B", "b")+om("M", "m")), &first.Snapshot, false)
	if one.Overwritten {
		t.Error("one deletion is taken for an overwrite")
	}
	// a sync that adds nothing to BonBon keeps the watch
	later := compare(t, string(first.Markdown), strings.Replace(string(first.BonBon), `text="B"`, `text="B2"`, 1), &first.Snapshot, false)
	if len(later.Snapshot.AddedToBonBon) != 2 {
		t.Errorf("forgotten: %v", later.Snapshot.AddedToBonBon)
	}
}

func TestAnUnreadableOutlineStops(t *testing.T) {
	if p, err := Compare([]byte(md("A", "a")), nil, snap("|A|a"), now, false); !errors.Is(err, ErrOutline) || p != nil {
		t.Errorf("%v %v", p, err)
	}
}

func TestTheFirstSyncOfTheAuthorsFiles(t *testing.T) {
	m, err := os.ReadFile("testdata/bookmarks.md")
	if err != nil {
		t.Fatal(err)
	}
	o, err := os.ReadFile("testdata/bookmarks.opml")
	if err != nil {
		t.Fatal(err)
	}
	p := compare(t, string(m), string(o), nil, false)
	count := map[string]int{}
	for _, c := range p.Changes {
		count[fmt.Sprint(c.Side, c.Op, c.Why)]++
	}
	want := map[string]int{fmt.Sprint(Markdown, OpAdd, Why(0)): 12, fmt.Sprint(BonBon, OpAdd, Why(0)): 3, fmt.Sprint(Markdown, OpRetitle, TitleConflict): 1}
	if fmt.Sprint(count) != fmt.Sprint(want) {
		t.Errorf("got %v want %v\n%s", count, want, show(p))
	}
	if n := len(p.Snapshot.Entries); n != 18 {
		t.Errorf("%d on both sides, want 3 shared and 15 added", n)
	}
	settled(t, p)
}
