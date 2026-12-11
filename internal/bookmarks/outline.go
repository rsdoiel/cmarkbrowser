package bookmarks

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/mail"
	"slices"
	"strings"
	"time"

	"github.com/rsdoiel/opml"
	"golang.org/x/text/encoding/charmap"
)

// ErrOutline marks a file that cannot be read as BonBon's bookmarks.
var ErrOutline = errors.New("cannot read BonBon's bookmarks")

// outlineDate is how an outline writes a time, always in GMT.
const outlineDate = "Mon, 02 Jan 2006 15:04:05 GMT"

/** Outline is BonBon's bookmarks file that has been read. It keeps the file's
 * bytes, and each edit starts from them (DR-0008, items 20 and 21).
 *
 * Example:
 *   o, err := bookmarks.ReadOutline(src)
 *   out, err := o.Apply(bookmarks.Changes{Delete: []int{0}})
 */
type Outline struct {
	src     []byte
	marks   []Bookmark
	created []time.Time // of each bookmark; zero when it has none
}

// node is a headline and the list it stands in.
type node struct {
	at     *opml.Outline
	parent *[]*opml.Outline
}

// headlines is an outline taken apart: its bookmarks and its folders, an
// empty one included.
type headlines struct {
	marks   []Bookmark
	nodes   []node // of each bookmark
	folders []struct {
		path []string
		at   *opml.Outline
	}
}

func (h *headlines) walk(list *[]*opml.Outline, path []string) {
	for _, o := range *list {
		if o == nil {
			continue
		}
		title := collapse(o.Text)
		if len(o.Outline) == 0 {
			if title == "-" { // a separator
				continue
			}
			if address, err := Normalize(o.URL); err == nil {
				if title == "" {
					title = address
				}
				b := Bookmark{Folder: slices.Clone(path), Title: title, Address: address}
				if t, err := mail.ParseDate(o.Created); err == nil {
					b.Date = t.Format("2006-01-02")
				}
				h.marks = append(h.marks, b)
				h.nodes = append(h.nodes, node{at: o, parent: list})
				continue
			}
			if o.URL != "" { // a bookmark of another kind
				continue
			}
		}
		// A headline with sub-heads is a folder, as in BonBon's menu, also
		// when it has an address.
		inner := path
		if title != "" {
			inner = append(slices.Clone(path), title)
			h.folders = append(h.folders, struct {
				path []string
				at   *opml.Outline
			}{inner, o})
		}
		h.walk(&o.Outline, inner)
	}
}

func take(src []byte) (*opml.OPML, *headlines, error) {
	doc, err := opml.Parse(src)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %s", ErrOutline, err)
	}
	h := &headlines{}
	h.walk(&doc.Body.Outline, nil)
	return doc, h, nil
}

/** ReadOutline reads BonBon's bookmarks. A headline with an http or https
 * address and nothing under it is a bookmark; one with sub-heads is a folder.
 * Separators, empty folders and other addresses are not bookmarks.
 *
 * Parameters:
 *   src ([]byte) — the whole file; it is copied
 *
 * Returns:
 *   *Outline — the file read
 *   error — wraps ErrOutline unless src is well formed OPML with a body
 *
 * Example:
 *   o, err := bookmarks.ReadOutline(src)
 */
func ReadOutline(src []byte) (*Outline, error) {
	if _, body, err := canonical(src); err != nil || !body {
		if err == nil {
			err = errors.New("it is not an OPML outline with a body")
		}
		return nil, fmt.Errorf("%w: %s", ErrOutline, err)
	}
	_, h, err := take(src)
	if err != nil {
		return nil, err
	}
	o := &Outline{src: bytes.Clone(src), marks: h.marks}
	for _, n := range h.nodes {
		t, _ := mail.ParseDate(n.at.Created)
		o.created = append(o.created, t)
	}
	return o, nil
}

/** Bookmarks returns the bookmarks in outline order.
 *
 * Returns:
 *   []Bookmark — a copy; an index in it names the bookmark in Changes. Line is
 *     0 and Date is the day in the time zone the file gives.
 *
 * Example:
 *   n := len(o.Bookmarks())
 */
func (o *Outline) Bookmarks() []Bookmark { return slices.Clone(o.marks) }

/** Apply makes the changes and returns the new file. The existing outline is
 * edited: attributes, order and separators stay. New top level entries go at the
 * top, newest first; entries of a folder go at its end, oldest first. The file
 * is written anew by the OPML library, which drops <lastCursor>; if it would
 * lose anything else, nothing is returned.
 *
 * Parameters:
 *   c (Changes) — the edits; indexes are those of Bookmarks
 *
 * Returns:
 *   []byte — the new file; the same bytes when c changes nothing
 *   error — wraps ErrEdit for an index that is not there, a bookmark both
 *     deleted and retitled, an empty folder name, or a change that cannot be
 *     made without losing something; ErrNotWeb for an entry that is not a web
 *     address
 *
 * Example:
 *   out, err := o.Apply(bookmarks.Changes{Retitle: map[int]string{0: "New"}})
 */
func (o *Outline) Apply(c Changes) ([]byte, error) {
	doc, h, err := take(o.src)
	if err != nil {
		return nil, err
	}
	if len(c.Readdress) > 0 {
		return nil, fmt.Errorf("%w: an address is not changed in BonBon's file", ErrEdit)
	}
	want := slices.Clone(h.marks)
	changed := false
	gone := map[int]bool{}
	for _, i := range c.Delete {
		if i < 0 || i >= len(h.nodes) {
			return nil, fmt.Errorf("%w: there is no bookmark %d", ErrEdit, i)
		}
		gone[i], changed = true, true
	}
	for i, title := range c.Retitle {
		if i < 0 || i >= len(h.nodes) || gone[i] {
			return nil, fmt.Errorf("%w: bookmark %d cannot be retitled", ErrEdit, i)
		}
		if title = collapse(title); title == "" {
			title = want[i].Address
		}
		if title != want[i].Title {
			h.nodes[i].at.Text, want[i].Title, changed = title, title, true
		}
	}
	if !changed && len(c.Add) == 0 {
		return bytes.Clone(o.src), nil
	}
	if err := o.lossless(); err != nil {
		return nil, err
	}

	entries := slices.Clone(c.Add)
	slices.SortStableFunc(entries, func(a, b Entry) int { return a.Created.Compare(b.Created) })
	var top []*opml.Outline // new at the top level, oldest first
	made := map[string]*opml.Outline{}
	var added []Bookmark
	for _, e := range entries {
		address, err := Normalize(e.Address)
		if err != nil {
			return nil, err
		}
		title := collapse(e.Title)
		if title == "" {
			title = address
		}
		var path []string
		for _, name := range e.Folder {
			if name = collapse(name); name == "" {
				return nil, fmt.Errorf("%w: a folder has no name", ErrEdit)
			}
			path = append(path, name)
		}
		added = append(added, Bookmark{Folder: path, Title: title, Address: address})
		when := ""
		if !e.Created.IsZero() {
			when = e.Created.UTC().Format(outlineDate)
		}
		var in *opml.Outline // the folder; nil is the top level
		depth := 0
		for n := len(path); n > 0 && in == nil; n-- {
			for _, f := range h.folders {
				if slices.Equal(f.path, path[:n]) && (in == nil || len(in.Outline) == 0) {
					in, depth = f.at, n
				}
			}
		}
		for ; depth < len(path); depth++ {
			key := strings.Join(path[:depth+1], "\x00")
			f := made[key]
			if f == nil {
				f = &opml.Outline{Text: path[depth], Created: when}
				made[key] = f
				if in == nil {
					top = append(top, f)
				} else {
					in.Outline = append(in.Outline, f)
				}
			}
			in = f
		}
		b := &opml.Outline{Text: title, URL: address, Type: "bookmark", Created: when,
			OtherAttr: opml.CustomAttrs{{Name: xml.Name{Local: "icon"}, Value: "bookmark"}}}
		if in == nil {
			top = append(top, b)
		} else {
			in.Outline = append(in.Outline, b)
		}
	}
	for i := range gone {
		n := h.nodes[i]
		*n.parent = slices.DeleteFunc(*n.parent, func(x *opml.Outline) bool { return x == n.at })
	}
	slices.Reverse(top)
	doc.Body.Outline = append(top, doc.Body.Outline...)

	out, err := opml.MarshalIndent(doc)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrEdit, err)
	}
	var kept []Bookmark
	for i, b := range want {
		if !gone[i] {
			kept = append(kept, b)
		}
	}
	read, err := ReadOutline(out)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrEdit, err)
	}
	// A folder with an address that was emptied is a bookmark from now on.
	extra := slices.Clone(read.marks)
	for _, b := range append(kept, added...) {
		i := slices.IndexFunc(extra, func(x Bookmark) bool { return same([]Bookmark{x}, []Bookmark{b}) })
		if i < 0 {
			return nil, fmt.Errorf("%w: %q would not be read back, so nothing was changed", ErrEdit, b.Title)
		}
		extra = slices.Delete(extra, i, i+1)
	}
	if len(extra) > 0 && len(gone) == 0 {
		return nil, fmt.Errorf("%w: the change would make other bookmarks, so nothing was changed", ErrEdit)
	}
	return out, nil
}

// lossless says whether writing the file again keeps all that it holds.
func (o *Outline) lossless() error {
	doc, _, err := take(o.src)
	if err != nil {
		return err
	}
	out, err := opml.MarshalIndent(doc)
	if err != nil {
		return fmt.Errorf("%w: %s", ErrEdit, err)
	}
	before, _, err1 := canonical(o.src)
	after, _, err2 := canonical(out)
	if err := errors.Join(err1, err2); err != nil || before != after {
		return fmt.Errorf("%w: writing BonBon's file again would lose part of it, so nothing was changed", ErrEdit)
	}
	return nil
}

// charsetReader decodes the encodings the opml module reads, under the same
// names, so that canonical accepts what opml.Parse does.
func charsetReader(label string, input io.Reader) (io.Reader, error) {
	switch strings.ToLower(strings.TrimSpace(label)) {
	case "iso-8859-1", "iso8859-1", "latin1", "latin-1", "us-ascii", "ascii":
		return charmap.ISO8859_1.NewDecoder().Reader(input), nil
	case "windows-1252", "cp1252":
		return charmap.Windows1252.NewDecoder().Reader(input), nil
	}
	return nil, fmt.Errorf("unsupported XML encoding %q", label)
}

// canonical is what an OPML file holds, whatever the layout and the order of
// attributes and head elements, with <lastCursor> and empty head elements left
// out (DR-0008, item 20, as relaxed 2026-12-03 and 2026-12-04). It also says
// whether there is a body.
func canonical(src []byte) (string, bool, error) {
	type element struct {
		local, name, text string
		attrs             int
		kids              []string
	}
	dec := xml.NewDecoder(bytes.NewReader(src))
	dec.CharsetReader = charsetReader
	stack := []*element{{}}
	body := false
	for {
		t, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", false, err
		}
		switch t := t.(type) {
		case xml.StartElement:
			if len(stack) == 1 && t.Name.Local != "opml" {
				return "", false, errors.New("it is not an OPML outline")
			}
			if len(stack) == 2 && t.Name.Local == "body" {
				body = true
			}
			var attrs []string
			for _, a := range t.Attr {
				attrs = append(attrs, fmt.Sprintf("%q %q=%q", a.Name.Space, a.Name.Local, a.Value))
			}
			slices.Sort(attrs)
			stack = append(stack, &element{local: t.Name.Local, attrs: len(attrs), name: fmt.Sprintf("%q %q %s", t.Name.Space, t.Name.Local, attrs)})
		case xml.CharData:
			stack[len(stack)-1].text += string(t)
		case xml.EndElement:
			e := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if t.Name.Local == "lastCursor" && len(stack) == 3 {
				continue
			}
			// BonBon writes <expansionState></expansionState> when nothing
			// is expanded, and the library leaves it out.
			if len(stack) == 3 && stack[2].local == "head" && e.attrs == 0 && len(e.kids) == 0 && strings.TrimSpace(e.text) == "" {
				continue
			}
			// outlines keep their order; other elements may move
			if t.Name.Local == "head" || t.Name.Local == "opml" {
				slices.Sort(e.kids)
			}
			s := fmt.Sprintf("<%s %q %s>", e.name, strings.TrimSpace(e.text), strings.Join(e.kids, ""))
			stack[len(stack)-1].kids = append(stack[len(stack)-1].kids, s)
		}
	}
	if len(stack) != 1 || len(stack[0].kids) != 1 {
		return "", false, errors.New("it is not one whole document")
	}
	return stack[0].kids[0], body, nil
}
