package render

import (
	"strings"
	"testing"
)

// shown is the rendered page without styling or the marker's Sentinel.
func shown(t *testing.T, src string) (string, []Link) {
	t.Helper()
	md, links := Prepare(src)
	out, err := Glamour{Style: "notty"}.Render(md, 100)
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(out, Sentinel, ""), links
}

func TestAutolinksAreNumberedLinks(t *testing.T) {
	src := "[a](a.md) then <https://example.org/x_y?a=1&b=2> and <me@example.org> and [z](z.md).\n"
	out, links := shown(t, src)
	want := []Link{
		{1, "a.md", "a"},
		{2, "https://example.org/x_y?a=1&b=2", "https://example.org/x_y?a=1&b=2"},
		{3, "mailto:me@example.org", "me@example.org"},
		{4, "z.md", "z"},
	}
	if len(links) != len(want) {
		t.Fatalf("links %#v", links)
	}
	for i, w := range want {
		if links[i] != w {
			t.Errorf("link %d: %#v, want %#v", i, links[i], w)
		}
	}
	for _, s := range []string{"a [1]", "https://example.org/x_y?a=1&b=2 [2]", "me@example.org [3]", "z [4]"} {
		if !strings.Contains(out, s) {
			t.Errorf("no %q in %q", s, out)
		}
	}
	if strings.Count(out, "example.org/x_y") != 1 || strings.Contains(out, "mailto:") {
		t.Errorf("an address is shown twice: %q", out)
	}
}

func TestLinksEndingInCodeHaveAMarkerAfterTheCode(t *testing.T) {
	src := "[`init`](a.md), [see `x`](b.md), [`` a`b ``](c.md), [*`e`*](d.md) and `<https://no.example/>`.\n"
	out, links := shown(t, src)
	if len(links) != 4 {
		t.Fatalf("links %#v", links)
	}
	for _, s := range []string{"init [1]", "x [2]", "a`b [3]", "e [4]"} {
		if !strings.Contains(strings.Join(strings.Fields(out), " "), s) {
			t.Errorf("no %q in %q", s, out)
		}
	}
	for _, bad := range []string{`\[`, "a.md", "d.md", "(#)"} {
		if strings.Contains(out, bad) {
			t.Errorf("%q in %q", bad, out)
		}
	}
	if !strings.Contains(out, "https://no.example/") {
		t.Errorf("code was changed: %q", out)
	}
}

func TestTheMarkerGoesOutsideTheCodeSpan(t *testing.T) {
	for src, want := range map[string]string{
		"[`init`](a.md)":     "[`init` " + Sentinel + `\[1\]](#)`,
		"[`` a`b ``](c.md)":  "[`` a`b `` " + Sentinel + `\[1\]](#)`,
		"[*`e`*](d.md)":      "[*`e`* " + Sentinel + `\[1\]](#)`,
		"[see `x`](b.md) ok": "[see `x` " + Sentinel + `\[1\]](#) ok`,
	} {
		if got, _ := Prepare(src); got != want {
			t.Errorf("%q: got %q, want %q", src, got, want)
		}
	}
}

func TestAnAutolinkAsLinkTextIsOneLink(t *testing.T) {
	out, links := shown(t, "[<https://t.example/>](a.md)\n")
	if len(links) != 1 || links[0].Dest != "a.md" || !strings.Contains(out, "https://t.example/ [1]") {
		t.Errorf("links %#v, %q", links, out)
	}
}
