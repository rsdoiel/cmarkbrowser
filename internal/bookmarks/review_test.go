package bookmarks

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

// P6 of plans/20261204-v008-plan.md: what an edit of the file changed, and a
// new address for one bookmark (cmarkbrowser DR-0009 items 9 and 10).

func names(l []Bookmark) string {
	var out []string
	for _, b := range l {
		out = append(out, strings.Join(b.Folder, "/")+":"+b.Title+" "+b.Address)
	}
	return strings.Join(out, "; ")
}

func TestDifferences(t *testing.T) {
	const before = "- [A](https://x.org/a)\n- [B](https://x.org/b)\n- [Twice](https://x.org/t)\n- [Twice](https://x.org/t)\n- F\n  - [C](https://x.org/c)\n"
	const after = "# Notes\n\n- [B2](https://x.org/b)\n- [A](https://x.org/a)\n- [Twice](https://x.org/t)\n- [C](https://x.org/c)\n- [D](https://x.org/d)\n"
	added, retitled, removed := Differences(Parse([]byte(before)).Bookmarks(), Parse([]byte(after)).Bookmarks())
	if got, want := names(added), ":C https://x.org/c; :D https://x.org/d"; got != want {
		t.Errorf("added %q, want %q", got, want)
	}
	if got, want := names(removed), ":Twice https://x.org/t; F:C https://x.org/c"; got != want {
		t.Errorf("removed %q, want %q", got, want)
	}
	if got := fmt.Sprint(len(retitled)); got != "1" || retitled[0].Old.Title != "B" || retitled[0].New.Title != "B2" {
		t.Errorf("retitled %+v", retitled)
	}
	if a, r, d := Differences(Parse([]byte(before)).Bookmarks(), Parse([]byte(before+"\ntext\n")).Bookmarks()); len(a)+len(r)+len(d) != 0 {
		t.Errorf("no change: %v %v %v", a, r, d)
	}
}

func TestReaddressChangesOnlyTheLink(t *testing.T) {
	for _, c := range []struct{ in, title, want string }{
		{"- [A](https://x.org/a) (2026-01-02)\n  a note\n", "", "- [A](https://y.org/n) (2026-01-02)\n  a note\n"},
		{"- [A](https://x.org/a \"tip (1)\")\n", "", "- [A](https://y.org/n \"tip (1)\")\n"},
		{"- [A](<https://x.org/a(1)>)\n", "", "- [A](https://y.org/n)\n"},
		{"- [A](https://x.org/a(1))\n", "", "- [A](https://y.org/n)\n"},
		{"- [A](https://x.org/a)\n", "New *one*", "- [New \\*one\\*](https://y.org/n)\n"},
		{"- <https://x.org/a>\n", "", "- [https://y.org/n](https://y.org/n)\n"},
		{"- [A][r]\n\n[r]: https://x.org/a\n", "", "- [A](https://y.org/n)\n\n[r]: https://x.org/a\n"},
	} {
		d := Parse([]byte("- [Other](https://x.org/o)\n" + c.in))
		if len(d.Bookmarks()) != 2 {
			t.Fatalf("%q: %v", c.in, d.Bookmarks())
		}
		ch := Changes{Readdress: map[int]string{1: "https://y.org/n"}}
		if c.title != "" {
			ch.Retitle = map[int]string{1: c.title}
		}
		out, err := d.Apply(ch)
		if want := "- [Other](https://x.org/o)\n" + c.want; err != nil || string(out) != want {
			t.Errorf("%q:\n got %q %v\nwant %q", c.in, out, err, want)
		}
	}
}

func TestReaddressRefuses(t *testing.T) {
	d := Parse([]byte("- [A](https://x.org/a)\n"))
	for _, c := range []struct {
		ch   Changes
		want error
	}{
		{Changes{Readdress: map[int]string{0: "file:///etc/passwd"}}, ErrNotWeb},
		{Changes{Readdress: map[int]string{0: ""}}, ErrNotWeb},
		{Changes{Readdress: map[int]string{1: "https://y.org/"}}, ErrEdit},
		{Changes{Readdress: map[int]string{0: "https://y.org/"}, Delete: []int{0}}, ErrEdit},
	} {
		if out, err := d.Apply(c.ch); !errors.Is(err, c.want) || out != nil {
			t.Errorf("%+v: %q %v", c.ch, out, err)
		}
	}
}
