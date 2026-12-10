package safe

import "testing"

func TestTextKeepsWhatATerminalCanShow(t *testing.T) {
	const in = "a\tb\r\nc é \u200f\u2060 \x1b[1m\x07\x00\x7f\u009b\u202e\u2066\u2028\ufeffd"
	if got, want := Text(in), "a\tb\nc é \u200f\u2060 [1md"; got != want {
		t.Errorf("%q, want %q", got, want)
	}
	if got := Line("a\r\nb\nc\td\x1b"); got != "a b c d" {
		t.Errorf("%q", got)
	}
}

func TestMarkdownRemovesReferencesToControlCharacters(t *testing.T) {
	for in, want := range map[string]string{
		"&#27;x": "�x", "&#27x": "�x", "&#x1B;": "�", "&#X1b;": "�",
		"`&#0000027;`": "`�`", "&#x202e;": "�", "&#7;": "�",
		// these render as text, and stay
		"&amp;#27;": "&amp;#27;", "&#38;": "&#38;", "&#9;": "&#9;", "&#233;": "&#233;", "&#155;": "&#155;",
	} {
		if got := Markdown(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}

func TestRenderedKeepsStylesAndHyperlinksOnly(t *testing.T) {
	const own = "\x1b[1;38;5;9mred\x1b[m \x1b]8;id=1;https://x.org/\x07link\x1b]8;;\x07\n"
	if got := Rendered(own); got != own {
		t.Errorf("%q", got)
	}
	if got := Rendered("a\x1b]0;t\x07b\x1b[2Jc\r"); got != "a]0;tb[2Jc" {
		t.Errorf("%q", got)
	}
}
