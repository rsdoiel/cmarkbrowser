// Package safe makes text from a page, a server or another program's file fit
// to put on a terminal, so that nothing in it can move the cursor, set a title,
// start an escape sequence or reorder what is read. XML and text shown as source
// are cleaned the same way by markdownweb.
package safe

import (
	"html"
	"regexp"
	"strings"
)

// unwanted reports whether r must not reach the terminal: a control character
// other than newline and tab, a bidirectional embedding, override or isolate, a
// line or paragraph separator, or a byte order mark. The directional marks that
// right-to-left text uses are kept.
func unwanted(r rune) bool {
	switch {
	case r == '\n' || r == '\t':
		return false
	case r < 0x20, r >= 0x7f && r <= 0x9f:
		return true
	}
	return r >= 0x202a && r <= 0x202e || r >= 0x2066 && r <= 0x2069 || r == 0x2028 || r == 0x2029 || r == 0xfeff
}

/** Text removes what must not reach a terminal, keeping newlines and tabs.
 *
 * Parameters:
 *   s (string) — text from outside the program
 *
 * Returns:
 *   string — the same text without control characters; CRLF as a newline
 *
 * Example:
 *   fmt.Print(safe.Text(preview))
 */
func Text(s string) string {
	return strings.Map(func(r rune) rune {
		if unwanted(r) {
			return -1
		}
		return r
	}, s)
}

/** Line is Text for something that is one line, such as a title or a message:
 * newlines and tabs become spaces.
 *
 * Parameters:
 *   s (string) — text from outside the program
 *
 * Returns:
 *   string — one line
 *
 * Example:
 *   title := safe.Line(page.Title())
 */
func Line(s string) string {
	return strings.NewReplacer("\r\n", " ", "\n", " ", "\t", " ").Replace(Text(strings.NewReplacer("\r\n", "\n", "\n", " ").Replace(s)))
}

var charRef = regexp.MustCompile(`&#(?:[0-9]+|[xX][0-9a-fA-F]+);?`)

/** Markdown cleans Markdown before it is rendered. Beyond Text, a character
 * reference to something unwanted, such as &#27;, is replaced by U+FFFD: the
 * renderer would decode it, in code as well as in prose.
 *
 * Parameters:
 *   s (string) — Markdown from a page
 *
 * Returns:
 *   string — Markdown that renders no control character
 *
 * Example:
 *   out, err := r.Render(safe.Markdown(body), 80)
 */
func Markdown(s string) string {
	return charRef.ReplaceAllStringFunc(Text(s), func(ref string) string {
		if strings.IndexFunc(html.UnescapeString(ref), unwanted) >= 0 {
			return "\uFFFD"
		}
		return ref
	})
}

// sequences are the two kinds the renderer writes: a style and a hyperlink.
var sequences = regexp.MustCompile(`\x1b\[[0-9;:]*m|\x1b\]8;[^\x00-\x1f\x7f-\x9f]*(?:\x07|\x1b\\)`)

/** Rendered is the second guard, on what a renderer wrote: styles and
 * hyperlinks pass, and every other escape sequence or control character is
 * broken, whatever let it through.
 *
 * Parameters:
 *   s (string) — terminal text
 *
 * Returns:
 *   string — the same text with only styles and hyperlinks as sequences
 *
 * Example:
 *   text := safe.Rendered(out)
 */
func Rendered(s string) string {
	var b strings.Builder
	at := 0
	for _, m := range sequences.FindAllStringIndex(s, -1) {
		b.WriteString(Text(s[at:m[0]]))
		b.WriteString(s[m[0]:m[1]])
		at = m[1]
	}
	b.WriteString(Text(s[at:]))
	return b.String()
}
