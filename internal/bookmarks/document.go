package bookmarks

import (
	"bytes"
	"errors"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/rsdoiel/frontmatter"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// ErrEdit marks a change that cannot be made to a bookmarks file without
// changing something else, or that names something the file does not hold.
var ErrEdit = errors.New("cannot edit the bookmarks file")

/** Bookmark is one bookmark read from a Markdown file: a list item that starts
 * with an http or https link.
 *
 * Fields:
 *   Folder ([]string) — the names of the list items it is nested under,
 *     outermost first; empty at the top level
 *   Title (string) — the link text as shown, without Markdown escaping or extra spaces
 *   Address (string) — the address, normalized as Normalize does
 *   Date (string) — the "2006-01-02" in parentheses after the link; "" for none
 *   Line (int) — the line of the file the link starts on, from 1
 *
 * Example:
 *   for _, b := range bookmarks.Parse(src).Bookmarks() { fmt.Println(b.Folder, b.Title) }
 */
type Bookmark struct {
	Folder               []string
	Title, Address, Date string
	Line                 int
}

/** Entry is a bookmark to be added.
 *
 * Fields:
 *   Folder ([]string) — the folder path; folders that are missing are made
 *   Title (string) — the title; the address is used when it is empty
 *   Address (string) — an http or https address
 *   Created (time.Time) — written as its date; the zero time writes no date
 *
 * Example:
 *   e := bookmarks.Entry{Folder: []string{"Tools"}, Title: "A", Address: "https://x.org/a", Created: now}
 */
type Entry struct {
	Folder         []string
	Title, Address string
	Created        time.Time
}

/** Changes is a set of edits to apply together.
 *
 * Fields:
 *   Retitle (map[int]string) — new titles, by index in Document.Bookmarks
 *   Delete ([]int) — bookmarks to delete, by index in Document.Bookmarks
 *   Add ([]Entry) — bookmarks to add
 *   Readdress (map[int]string) — new addresses, by index in
 *     Document.Bookmarks; Outline.Apply does not take these
 *
 * Example:
 *   c := bookmarks.Changes{Retitle: map[int]string{0: "New"}, Delete: []int{2}}
 */
type Changes struct {
	Retitle map[int]string
	Delete  []int
	Add     []Entry

	Readdress map[int]string
}

// span is where a list item and, for a bookmark, its link are in the file.
type span struct {
	marker, markerEnd int // the list marker
	text, textEnd     int // the item's first text, to the end of its last line
	last              int // the end of everything parsed inside the item

	linkEnd          int // just past the link
	labelAt, labelTo int // the link text
	inline           bool
	more             bool // the item holds more than its first text

	lists    []sublist  // of a bookmark
	promoted []Bookmark // what its lists hold once they are a level up
}

// sublist is a list directly under an item: the lines it takes and how far in
// from the item's marker it stands.
type sublist struct{ from, to, in int }

// folder is a list item that is not a bookmark: one that has bookmarks under it,
// or may be given some.
type folder struct {
	path     []string
	at       span
	children []span
	holds    bool // it has bookmarks under it
}

/** Document is a bookmarks file that has been read. It keeps the file's bytes:
 * an edit changes only the lines of the bookmarks it names (DR-0008, items 16
 * to 19).
 *
 * Example:
 *   d := bookmarks.Parse(src)
 *   out, err := d.Apply(bookmarks.Changes{Delete: []int{0}})
 */
type Document struct {
	src     []byte
	marks   []Bookmark
	spans   []span
	folders []*folder
}

/** Parse reads a Markdown bookmarks file. A list item that starts with an http
 * or https link is a bookmark; any other list item with bookmarks nested under it
 * is a folder. Headings make no folders. Links in prose, in code, in front matter
 * or nested under a bookmark as notes are ignored. Any text can be read.
 *
 * Parameters:
 *   src ([]byte) — the whole file; it is copied
 *
 * Returns:
 *   *Document — the file read
 *
 * Example:
 *   d := bookmarks.Parse([]byte("- Tools\n  - [A](https://x.org/a)\n"))
 *   d.Bookmarks()[0].Folder // ["Tools"]
 */
func Parse(src []byte) *Document {
	d := &Document{src: bytes.Clone(src)}
	base := 0
	if _, at, found, err := frontmatter.Block(d.src); found && err == nil {
		base = at
	} else if bytes.HasPrefix(d.src, []byte("\ufeff")) {
		base = len("\ufeff")
	}
	body := d.src[base:]
	d.walk(goldmark.New().Parser().Parse(text.NewReader(body)), body, base, nil, nil)
	return d
}

/** Bookmarks returns the bookmarks in the order they are in the file.
 *
 * Returns:
 *   []Bookmark — a copy; an index in it names the bookmark in Changes
 *
 * Example:
 *   n := len(bookmarks.Parse(src).Bookmarks())
 */
func (d *Document) Bookmarks() []Bookmark { return slices.Clone(d.marks) }

func (d *Document) walk(n ast.Node, body []byte, base int, path []string, above []*folder) {
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		item, ok := c.(*ast.ListItem)
		if !ok {
			d.walk(c, body, base, path, above)
			continue
		}
		first := item.FirstChild()
		at, ok := d.locate(item, base)
		if !ok { // no text of its own: not a bookmark and not a name
			d.walk(item, body, base, path, above)
			continue
		}
		if len(above) > 0 {
			above[len(above)-1].children = append(above[len(above)-1].children, at)
		}
		if address, ok := webLink(first.FirstChild(), body); ok && d.linkSpan(&at) {
			d.marks = append(d.marks, Bookmark{
				Folder:  slices.Clone(path),
				Title:   visible(first.FirstChild(), body),
				Address: address,
				Date:    dateAfter(d.src[at.linkEnd:at.textEnd]),
				Line:    bytes.Count(d.src[:at.text], []byte("\n")) + 1,
			})
			d.sublists(item, body, base, path, &at)
			d.spans = append(d.spans, at)
			for _, f := range above {
				f.holds = true
			}
			continue // what is nested under a bookmark is its notes
		}
		name := visible(first, body)
		if name == "" {
			d.walk(item, body, base, path, above)
			continue
		}
		f := &folder{path: append(slices.Clone(path), name), at: at}
		d.folders = append(d.folders, f)
		d.walk(item, body, base, f.path, append(slices.Clone(above), f))
	}
}

// sublists notes where a bookmark's lists are, and reads them as they would be
// read a level up.
func (d *Document) sublists(item ast.Node, body []byte, base int, path []string, at *span) {
	parent := column(d.src[d.lineStart(at.marker):at.marker])
	after := at.textEnd // the end of what stands before the next block
	for c := item.FirstChild().NextSibling(); c != nil; c = c.NextSibling() {
		if list, ok := c.(*ast.List); ok {
			if l, ok := d.listLines(after, d.lastStop(list, base), parent); ok {
				at.lists = append(at.lists, l)
				up := &Document{src: d.src}
				up.walk(list, body, base, path, nil)
				at.promoted = append(at.promoted, up.marks...)
				after = l.to
				continue
			}
		}
		after = max(after, d.lastStop(c, base))
	}
}

var markerStart = regexp.MustCompile(`^(?:[-+*]|\d{1,9}[.)])(?:\s|$)`)

// listLines finds the lines of the list that starts at or after from, under an
// item whose marker is in column parent. last is the end of what was parsed in it.
func (d *Document) listLines(from, last, parent int) (sublist, bool) {
	var l sublist
	found, blank, own := false, false, 0
	for i := from; i < len(d.src); i = d.lineEnd(i) {
		line := d.src[i:d.lineEnd(i)]
		rest := bytes.TrimLeft(line, " \t>\r\n")
		if len(rest) == 0 {
			blank = true
			continue
		}
		in := column(line[:len(line)-len(rest)])
		marker := markerStart.Match(rest)
		switch {
		case !found:
			if !marker {
				continue
			}
			found, own, l = true, in, sublist{from: i, in: in - parent}
		case !(in > own || in == own && marker || !blank && in > parent):
			return l, l.in > 0
		}
		l.to, blank = d.lineEnd(i), false
	}
	if found {
		l.to = max(l.to, last)
	}
	return l, found && l.in > 0
}

// lastStop is the end of the last line parsed in a block or anything inside it.
func (d *Document) lastStop(n ast.Node, base int) int {
	end := 0
	ast.Walk(n, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering && n.Type() == ast.TypeBlock {
			if l := n.Lines(); l != nil && l.Len() > 0 {
				end = max(end, d.lineEnd(base+l.At(l.Len()-1).Stop-1))
			}
		}
		return ast.WalkContinue, nil
	})
	return end
}

// outdent moves the lines of a list left by its distance from the item above.
// Blank lines, and anything before and including block quote marks, are kept.
func (d *Document) outdent(l sublist) []splice {
	var out []splice
	for i := l.from; i < l.to; i = d.lineEnd(i) {
		line := d.src[i:d.lineEnd(i)]
		start := 0
		if q := bytes.LastIndexByte(line[:len(line)-len(bytes.TrimLeft(line, " \t>"))], '>'); q >= 0 {
			start = q + 1
			if start < len(line) && line[start] == ' ' {
				start++
			}
		}
		end, width := start, 0
		for end < len(line) && width < l.in && (line[end] == ' ' || line[end] == '\t') {
			end++
			width = column(line[start:end])
		}
		if end > start {
			out = append(out, splice{from: i + start, to: i + end, text: strings.Repeat(" ", max(0, width-l.in))})
		}
	}
	return out
}

// locate finds a list item's marker and first text.
func (d *Document) locate(item *ast.ListItem, base int) (span, bool) {
	first := item.FirstChild()
	switch first.(type) {
	case *ast.TextBlock, *ast.Paragraph:
	default:
		return span{}, false
	}
	lines := first.Lines()
	if lines.Len() == 0 {
		return span{}, false
	}
	at := span{text: base + lines.At(0).Start, more: first.NextSibling() != nil}
	at.textEnd = d.lineEnd(base + lines.At(lines.Len()-1).Stop - 1)
	q := at.text
	for q > 0 && strings.IndexByte(" \t\r\n>", d.src[q-1]) >= 0 {
		q--
	}
	if q == 0 {
		return span{}, false
	}
	at.markerEnd, at.marker = q, q-1
	if c := d.src[q-1]; c == '.' || c == ')' {
		for at.marker > 0 && d.src[at.marker-1] >= '0' && d.src[at.marker-1] <= '9' {
			at.marker--
		}
	}
	at.last = max(at.textEnd, d.lastStop(item, base))
	return at, true
}

// webLink says whether n is a link to an http or https address.
func webLink(n ast.Node, body []byte) (string, bool) {
	var dest string
	switch l := n.(type) {
	case *ast.Link:
		dest = decode(string(l.Destination))
	case *ast.AutoLink:
		dest = string(l.URL(body))
	default:
		return "", false
	}
	a, err := Normalize(dest)
	return a, err == nil
}

/** Normalize returns address as it is kept in a bookmarks file, which is also
 * how two bookmarks are told apart (DR-0008, item 13).
 *
 * Parameters:
 *   address (string) — an address, as typed or as written in a file
 *
 * Returns:
 *   string — the normalized address
 *   error — wraps ErrNotWeb unless it is http or https with a host
 *
 * Example:
 *   a, _ := bookmarks.Normalize(" HTTPS://x.org/a b ") // "https://x.org/a%20b"
 */
func Normalize(address string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(address))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", fmt.Errorf("%w: %q", ErrNotWeb, address)
	}
	return u.String(), nil
}

// visible is the text of a node as shown: no markup, escapes or extra spaces.
func visible(n ast.Node, body []byte) string {
	var out, raw strings.Builder
	flush := func() {
		out.WriteString(decode(raw.String()))
		raw.Reset()
	}
	var visit func(ast.Node, bool)
	visit = func(n ast.Node, code bool) {
		switch t := n.(type) {
		case *ast.Text:
			if code {
				out.Write(t.Segment.Value(body))
			} else {
				raw.Write(t.Segment.Value(body))
			}
			if t.SoftLineBreak() || t.HardLineBreak() {
				flush()
				out.WriteByte(' ')
			}
		case *ast.String:
			raw.Write(t.Value)
		case *ast.AutoLink:
			flush()
			out.Write(t.Label(body))
		case *ast.CodeSpan:
			flush()
			code = true
		}
		for c := n.FirstChild(); c != nil; c = c.NextSibling() {
			visit(c, code)
		}
	}
	visit(n, false)
	flush()
	return collapse(out.String())
}

var entity = regexp.MustCompile(`^&(#[0-9]{1,7}|#[xX][0-9a-fA-F]{1,6}|[A-Za-z][A-Za-z0-9]{1,31});`)

// decode reads backslash escapes and character references, in one pass.
func decode(s string) string {
	var sb strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) && util.IsPunct(s[i+1]) {
			i++
		} else if s[i] == '&' {
			if m := entity.FindString(s[i:]); m != "" {
				sb.WriteString(html.UnescapeString(m))
				i += len(m) - 1
				continue
			}
		}
		sb.WriteByte(s[i])
	}
	return sb.String()
}

func collapse(s string) string { return strings.Join(strings.Fields(s), " ") }

// destination is where an inline link's destination is, angle brackets
// included; a title after it is not part of it.
func (d *Document) destination(at span) (from, to int, ok bool) {
	s := d.src
	from = at.labelTo + 2 // past "]("
	if from > at.linkEnd || s[from-1] != '(' {
		return 0, 0, false
	}
	for from < at.linkEnd && strings.IndexByte(" \t\r\n", s[from]) >= 0 {
		from++
	}
	if s[from] == '<' {
		for to = from + 1; to < at.linkEnd; to++ {
			switch s[to] {
			case '\\':
				to++
			case '>':
				return from, to + 1, true
			}
		}
		return 0, 0, false
	}
	parens := 0
	for to = from; to < at.linkEnd-1 && strings.IndexByte(" \t\r\n", s[to]) < 0; to++ {
		switch s[to] {
		case '\\':
			to++
		case '(':
			parens++
		case ')':
			parens--
		}
	}
	return from, to, parens == 0 && to > from
}

// linkSpan finds the link that starts at at.text.
func (d *Document) linkSpan(at *span) bool {
	s, i := d.src, at.text
	if s[i] == '<' {
		j := bytes.IndexByte(s[i:], '>')
		if j < 0 {
			return false
		}
		at.labelAt, at.labelTo, at.linkEnd = i+1, i+j, i+j+1
		return true
	}
	if s[i] != '[' {
		return false
	}
	depth, j := 0, i
	for ; j < len(s); j++ {
		switch s[j] {
		case '\\':
			j++
			continue
		case '`':
			n := run(s, j)
			k := j + n
			for k < len(s) && !(s[k] == '`' && run(s, k) == n) {
				k += max(1, run(s, k))
			}
			if k >= len(s) {
				k = j // no closing run: the backquotes are text
			}
			j = k + n - 1
			continue
		case '[':
			depth++
		case ']':
			depth--
		}
		if depth == 0 {
			break
		}
	}
	if j >= len(s) {
		return false
	}
	at.labelAt, at.labelTo, at.linkEnd = i+1, j, j+1
	if k := j + 1; k < len(s) && s[k] == '(' {
		// the destination and title: to the matching parenthesis, which
		// angle brackets and quotes cannot end
		parens, closer := 0, byte(0)
		for ; k < len(s); k++ {
			switch c := s[k]; {
			case c == '\\':
				k++
			case closer != 0:
				if c == closer {
					closer = 0
				}
			case c == '<' && s[k-1] == '(':
				closer = '>'
			case (c == '"' || c == '\'') && strings.IndexByte(" \t\r\n", s[k-1]) >= 0:
				closer = c
			case c == '(':
				parens++
			case c == ')':
				if parens--; parens == 0 {
					at.linkEnd, at.inline = k+1, true
					return true
				}
			}
		}
		return false
	} else if k < len(s) && s[k] == '[' {
		e := bytes.IndexByte(s[k:], ']')
		if e < 0 {
			return false
		}
		at.linkEnd = k + e + 1
	}
	return true
}

// run counts the backquotes at s[i].
func run(s []byte, i int) int {
	n := 0
	for i+n < len(s) && s[i+n] == '`' {
		n++
	}
	return n
}

var (
	dateStart = regexp.MustCompile(`^\s*\((\d{4}-\d{2}-\d{2})(?: \d{2}:\d{2})?\)`)
	dateOnly  = regexp.MustCompile(`^\s*(?:\(\d{4}-\d{2}-\d{2}(?: \d{2}:\d{2})?\))?\s*$`)
)

func dateAfter(rest []byte) string {
	if m := dateStart.FindSubmatch(rest); m != nil {
		return string(m[1])
	}
	return ""
}

func (d *Document) lineStart(i int) int { return bytes.LastIndexByte(d.src[:i], '\n') + 1 }

func (d *Document) lineEnd(i int) int {
	if j := bytes.IndexByte(d.src[i:], '\n'); j >= 0 {
		return i + j + 1
	}
	return len(d.src)
}

// column is the width of b, with tabs to the next multiple of four.
func column(b []byte) int {
	n := 0
	for _, c := range b {
		if c == '\t' {
			n += 4 - n%4
		} else {
			n++
		}
	}
	return n
}

// prefix is what stands before an item's marker on its line.
func (d *Document) prefix(at span) string { return string(d.src[d.lineStart(at.marker):at.marker]) }

// plain says whether a prefix is only indentation and block quote marks.
func plain(prefix string) bool { return strings.Trim(prefix, " \t>") == "" }

// contentWidth is the distance from an item's marker to its text.
func (d *Document) contentWidth(at span) int {
	if d.lineStart(at.marker) == d.lineStart(at.text) {
		return at.text - at.marker
	}
	return at.markerEnd - at.marker + 1
}

// itemEnd is where a list item ends: past the lines indented under its marker
// and past everything parsed inside it, blank lines after it left out.
func (d *Document) itemEnd(at span) int {
	marker := column(d.src[d.lineStart(at.marker):at.marker])
	content := marker + d.contentWidth(at)
	end, blank := d.lineEnd(at.marker), false
	for i := end; i < len(d.src); i = d.lineEnd(i) {
		line := d.src[i:d.lineEnd(i)]
		rest := bytes.TrimLeft(line, " \t>\r\n")
		if len(rest) == 0 {
			blank = true
			continue
		}
		in := column(line[:len(line)-len(rest)])
		if in < content && (blank || in <= marker) {
			break
		}
		end, blank = d.lineEnd(i), false
	}
	return max(end, at.last)
}

// splice replaces d.src[from:to] with text.
type splice struct {
	from, to int
	text     string
	depth    int // of the folder inserted into; 0 at the top level
}

/** Apply makes the changes and returns the new file. Only the lines of the
 * bookmarks named change. A deleted bookmark whose line holds only the link and
 * a date, with nothing nested under it, loses the line; otherwise only the link
 * goes and the text stays, and a list nested under it moves up one level, where
 * its items that start with a web link are bookmarks. New top level entries go at the end of the file and
 * folder entries at the end of their folder, oldest first. The result is read
 * back before it is returned: if it would hold other bookmarks than asked for,
 * nothing is returned.
 *
 * Parameters:
 *   c (Changes) — the edits; indexes are those of Bookmarks
 *
 * Returns:
 *   []byte — the new file; the same bytes when c changes nothing
 *   error — wraps ErrEdit for an index that is not there, a bookmark both
 *     deleted and retitled or readdressed, an empty folder name, or a change
 *     that cannot be made alone; ErrNotWeb for an entry or a new address that
 *     is not a web address
 *
 * Example:
 *   out, err := d.Apply(bookmarks.Changes{Add: []bookmarks.Entry{{Title: "A", Address: "https://x.org/a"}}})
 */
func (d *Document) Apply(c Changes) ([]byte, error) {
	eol := "\n"
	if bytes.Contains(d.src, []byte("\r\n")) {
		eol = "\r\n"
	}
	want := slices.Clone(d.marks)
	var promoted []Bookmark
	gone := map[int]bool{}
	var splices []splice
	for _, i := range c.Delete {
		if i < 0 || i >= len(d.marks) {
			return nil, fmt.Errorf("%w: there is no bookmark %d", ErrEdit, i)
		}
		if gone[i] {
			continue
		}
		gone[i] = true
		at := d.spans[i]
		if !at.more && plain(d.prefix(at)) && dateOnly.Match(d.src[at.linkEnd:at.textEnd]) {
			splices = append(splices, splice{from: d.lineStart(at.marker), to: at.textEnd})
		} else {
			splices = append(splices, splice{from: at.text, to: at.linkEnd, text: lead(string(d.src[at.labelAt:at.labelTo]))})
			for _, l := range at.lists {
				splices = append(splices, d.outdent(l)...)
			}
			promoted = append(promoted, at.promoted...)
		}
	}
	edited := map[int]bool{}
	for i := range c.Retitle {
		edited[i] = true
	}
	for i := range c.Readdress {
		edited[i] = true
	}
	for i := range edited {
		if i < 0 || i >= len(d.marks) {
			return nil, fmt.Errorf("%w: there is no bookmark %d", ErrEdit, i)
		}
		if gone[i] {
			return nil, fmt.Errorf("%w: bookmark %d is both deleted and changed", ErrEdit, i)
		}
		at, b := d.spans[i], d.marks[i]
		title, address := b.Title, b.Address
		if t, ok := c.Retitle[i]; ok {
			title = collapse(t)
		}
		if a, ok := c.Readdress[i]; ok {
			a, err := Normalize(a)
			if err != nil {
				return nil, err
			}
			address = a
		}
		// the label of <address> is the address itself, so it follows it
		if title == "" || d.src[at.text] == '<' && title == b.Address {
			title = address
		}
		if title == b.Title && address == b.Address {
			continue
		}
		want[i].Title, want[i].Address = title, address
		from, to, found := 0, 0, false
		if at.inline {
			from, to, found = d.destination(at)
		}
		switch {
		case address == b.Address && at.inline:
			splices = append(splices, splice{from: at.labelAt, to: at.labelTo, text: escape(title)})
		case found:
			if title != b.Title {
				splices = append(splices, splice{from: at.labelAt, to: at.labelTo, text: escape(title)})
			}
			splices = append(splices, splice{from: from, to: to, text: dest(address)})
		default: // an autolink or a reference: the whole link is written anew
			splices = append(splices, splice{from: at.text, to: at.linkEnd, text: "[" + escape(title) + "](" + dest(address) + ")"})
		}
	}
	kept := want[:0]
	for i, b := range want {
		if !gone[i] {
			kept = append(kept, b)
		}
	}
	kept = append(kept, promoted...)
	added, inserts, err := d.additions(c.Add, eol)
	if err != nil {
		return nil, err
	}
	want, splices = append(kept, added...), append(splices, inserts...)

	// Insertions come before a replacement at the same place, and the deeper
	// folder's before its parent's.
	slices.SortStableFunc(splices, func(a, b splice) int {
		if a.from != b.from {
			return a.from - b.from
		}
		if a.to != b.to {
			return a.to - b.to
		}
		return b.depth - a.depth
	})
	var out []byte
	done, openEnd := 0, false
	for _, s := range splices {
		if s.from < done {
			return nil, fmt.Errorf("%w: two changes overlap", ErrEdit)
		}
		out = append(out, d.src[done:s.from]...)
		insert := s.from == s.to && strings.HasSuffix(s.text, eol)
		if insert && len(out) > 0 && out[len(out)-1] != '\n' && !bytes.Equal(out, []byte("\ufeff")) {
			out = append(out, eol...)
		}
		out = append(out, s.text...)
		done = s.to
		if insert {
			// a file with no final newline keeps none after a folder entry
			openEnd = s.depth > 0 && s.from == len(d.src) && len(d.src) > 0 && d.src[len(d.src)-1] != '\n'
		}
	}
	out = append(out, d.src[done:]...)
	if openEnd {
		out = bytes.TrimSuffix(out, []byte(eol))
	}
	if !same(Parse(out).marks, want) {
		return nil, fmt.Errorf("%w: the change would alter other bookmarks, so nothing was changed", ErrEdit)
	}
	return out, nil
}

// same says whether two lists hold the same bookmarks, in any order.
func same(a, b []Bookmark) bool {
	keys := func(l []Bookmark) []string {
		out := make([]string, len(l))
		for i, m := range l {
			out[i] = fmt.Sprintf("%q %q %q", m.Folder, m.Title, m.Address)
		}
		slices.Sort(out)
		return out
	}
	return slices.Equal(keys(a), keys(b))
}

var blockStart = regexp.MustCompile("^(?:[-+*](?:\\s|$)|#{1,6}(?:\\s|$)|>|```|~~~|(?:-\\s*){3,}$|(?:\\*\\s*){3,}$|(?:_\\s*){3,}$)")

var orderedStart = regexp.MustCompile(`^(\d{1,9})([.)](?:\s|$))`)

// lead escapes text that would start a block when it begins a list item.
func lead(s string) string {
	s = strings.TrimLeft(s, " \t")
	if blockStart.MatchString(s) {
		return `\` + s
	}
	return orderedStart.ReplaceAllString(s, `$1\$2`)
}

// pending is what is to be inserted in one place: bookmarks and new folders.
type pending struct {
	name string // of a new folder; "" for a bookmark
	line string // of a bookmark, without its marker
	kids []*pending
}

// additions turns the entries into insertions.
func (d *Document) additions(entries []Entry, eol string) ([]Bookmark, []splice, error) {
	entries = slices.Clone(entries)
	slices.SortStableFunc(entries, func(a, b Entry) int { return a.Created.Compare(b.Created) })
	var added []Bookmark
	var places []*folder // nil is the top level
	trees := map[*folder]*pending{}
	for _, e := range entries {
		address, err := Normalize(e.Address)
		if err != nil {
			return nil, nil, err
		}
		title := collapse(e.Title)
		if title == "" {
			title = address
		}
		var path []string
		for _, name := range e.Folder {
			if name = collapse(name); name == "" {
				return nil, nil, fmt.Errorf("%w: a folder has no name", ErrEdit)
			}
			path = append(path, name)
		}
		added = append(added, Bookmark{Folder: path, Title: title, Address: address})
		place, depth := d.deepest(path)
		node := trees[place]
		if node == nil {
			node = &pending{}
			trees[place], places = node, append(places, place)
		}
		for _, name := range path[depth:] {
			i := slices.IndexFunc(node.kids, func(k *pending) bool { return k.name == name })
			if i < 0 {
				i = len(node.kids)
				node.kids = append(node.kids, &pending{name: name})
			}
			node = node.kids[i]
		}
		line := "[" + escape(title) + "](" + dest(address) + ")"
		if !e.Created.IsZero() {
			line += " (" + e.Created.Format("2006-01-02") + ")"
		}
		node.kids = append(node.kids, &pending{line: line})
	}
	var out []splice
	for _, place := range places {
		var sb strings.Builder
		if place == nil {
			if len(bytes.TrimPrefix(d.src, []byte("\ufeff"))) == 0 {
				sb.WriteString(strings.ReplaceAll(heading, "\n", eol))
			}
			render(&sb, trees[place].kids, "", "-", eol)
			text := sb.String()
			out = append(out, splice{from: len(d.src), to: len(d.src), text: text})
			continue
		}
		indent, marker := d.childStyle(place)
		render(&sb, trees[place].kids, indent, marker, eol)
		end := d.itemEnd(place.at)
		out = append(out, splice{from: end, to: end, text: sb.String(), depth: len(place.path)})
	}
	return added, out, nil
}

// deepest finds the folder in the file that holds most of path, and how much.
// Of two with the same path, one that has bookmarks is taken first.
func (d *Document) deepest(path []string) (*folder, int) {
	for n := len(path); n > 0; n-- {
		var found *folder
		for _, f := range d.folders {
			if slices.Equal(f.path, path[:n]) && (found == nil || !found.holds && f.holds) {
				found = f
			}
		}
		if found != nil {
			return found, n
		}
	}
	return nil, 0
}

// childStyle is the indentation and marker of a new item in a folder: those of
// its last item, else under its text.
func (d *Document) childStyle(f *folder) (string, string) {
	for i := len(f.children) - 1; i >= 0; i-- {
		at := f.children[i]
		if p := d.prefix(at); plain(p) {
			marker := string(d.src[at.marker:at.markerEnd])
			if n, err := strconv.Atoi(marker[:len(marker)-1]); err == nil {
				marker = strconv.Itoa(n+1) + marker[len(marker)-1:]
			}
			return p, marker
		}
	}
	quoted := strings.Map(func(r rune) rune {
		if r == '>' || r == '\t' {
			return r
		}
		return ' '
	}, d.prefix(f.at))
	return quoted + strings.Repeat(" ", d.contentWidth(f.at)), "-"
}

// render writes new list items.
func render(sb *strings.Builder, kids []*pending, indent, marker, eol string) {
	for _, k := range kids {
		body := k.line
		if k.name != "" {
			body = lead(escape(k.name))
		}
		sb.WriteString(indent + marker + " " + body + eol)
		if k.name != "" {
			under := strings.Map(func(r rune) rune {
				if r == '>' || r == '\t' {
					return r
				}
				return ' '
			}, indent)
			render(sb, k.kids, under+strings.Repeat(" ", len(marker)+1), "-", eol)
		}
		if n, err := strconv.Atoi(marker[:len(marker)-1]); err == nil {
			marker = strconv.Itoa(n+1) + marker[len(marker)-1:]
		}
	}
}
