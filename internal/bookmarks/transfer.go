package bookmarks

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/mail"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/rsdoiel/opml"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

// Format is a form bookmarks are imported from and exported to.
type Format int

// The formats (cmarkbrowser DR-0014 item 3).
const (
	FormatMarkdown Format = iota + 1
	FormatOPML
)

var (
	// ErrFormat marks a file name whose extension names no format.
	ErrFormat = errors.New("the name must end in .md, .markdown or .opml")
	// ErrNotText marks a Markdown source that is not UTF-8 text.
	ErrNotText = errors.New("it is not text")
	// ErrImportOPML marks an OPML source that cannot be imported.
	ErrImportOPML = errors.New("cannot read the OPML")
)

/** FormatOf says which format a file's name asks for, by its extension in any
 * case.
 *
 * Parameters:
 *   path (string) — a file name
 *
 * Returns:
 *   Format — FormatMarkdown or FormatOPML
 *   error — wraps ErrFormat for any other name
 *
 * Example:
 *   f, err := bookmarks.FormatOf("feeds.opml") // FormatOPML
 */
func FormatOf(path string) (Format, error) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".markdown":
		return FormatMarkdown, nil
	case ".opml":
		return FormatOPML, nil
	}
	return 0, fmt.Errorf("%s: %w", path, ErrFormat)
}

/** Imported is what Import made.
 *
 * Fields:
 *   Data ([]byte) — the bookmarks file with the additions; the list's own bytes
 *     when nothing was added
 *   Added (int) — bookmarks added
 *   Duplicate (int) — skipped because the address was already there
 *   Skipped (int) — skipped because there is no http or https address to keep
 *
 * Example:
 *   r, err := bookmarks.Import(list, src, bookmarks.FormatOPML)
 */
type Imported struct {
	Data                      []byte
	Added, Duplicate, Skipped int
}

/** Import adds the bookmarks of src to a Markdown bookmarks file. It only adds:
 * folders are kept, and an address already in the list, in any folder, or met
 * twice in src, is skipped (cmarkbrowser DR-0014 item 4). In OPML a headline
 * with no url is read from its htmlUrl (item 7).
 *
 * Parameters:
 *   list ([]byte) — the bookmarks file; empty or nil when there is none yet
 *   src ([]byte) — the file being imported
 *   format (Format) — what src is
 *
 * Returns:
 *   Imported — the new file and the counts; zero with an error
 *   error — wraps ErrImportOPML, ErrNotText or ErrEdit
 *
 * Example:
 *   r, err := bookmarks.Import(list, src, bookmarks.FormatOPML)
 *   if err == nil && r.Added > 0 { os.WriteFile(path, r.Data, 0o644) }
 */
func Import(list, src []byte, format Format) (Imported, error) {
	var entries []Entry
	var skipped int
	var err error
	switch format {
	case FormatOPML:
		entries, skipped, err = outlineEntries(src)
	case FormatMarkdown:
		entries, skipped, err = markdownEntries(src)
	default:
		err = ErrFormat
	}
	if err != nil {
		return Imported{}, err
	}
	doc := Parse(list)
	seen := map[string]bool{}
	for _, b := range doc.marks {
		seen[b.Address] = true
	}
	r := Imported{Data: bytes.Clone(list), Skipped: skipped}
	var add []Entry
	for _, e := range entries {
		address, err := Normalize(e.Address)
		switch {
		case err != nil:
			r.Skipped++
		case seen[address]:
			r.Duplicate++
		default:
			seen[address] = true
			add = append(add, e)
		}
	}
	if len(add) > 0 {
		if r.Data, err = doc.Apply(Changes{Add: add}); err != nil {
			return Imported{}, err
		}
		r.Added = len(add)
	}
	return r, nil
}

// markdownEntries reads a Markdown list of bookmarks, and counts the list items
// that are a link with no web address and nothing under them.
func markdownEntries(src []byte) ([]Entry, int, error) {
	if !utf8.Valid(src) || bytes.IndexByte(src, 0) >= 0 {
		return nil, 0, ErrNotText
	}
	var entries []Entry
	for _, b := range Parse(src).marks {
		e := Entry{Folder: b.Folder, Title: b.Title, Address: b.Address}
		if d, err := time.ParseInLocation("2006-01-02", b.Date, time.Local); err == nil {
			e.Created = d.Add(12 * time.Hour)
		}
		entries = append(entries, e)
	}
	skipped := 0
	doc := goldmark.New().Parser().Parse(text.NewReader(src))
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		item, ok := n.(*ast.ListItem)
		if !ok || !entering || item.FirstChild() == nil {
			return ast.WalkContinue, nil
		}
		switch link := item.FirstChild().FirstChild().(type) {
		case *ast.AutoLink:
			if _, err := Normalize(string(link.URL(src))); err == nil {
				return ast.WalkSkipChildren, nil // a bookmark: the rest is its notes
			}
		case *ast.Link:
			if _, err := Normalize(string(link.Destination)); err == nil {
				return ast.WalkSkipChildren, nil
			}
			if item.ChildCount() == 1 { // with a list under it, it is a folder
				skipped++
			}
		}
		return ast.WalkContinue, nil
	})
	return entries, skipped, nil
}

// checkOutline says whether src is one whole OPML document with a body, which
// opml.Parse does not ask. Only element names are read, so in a single-byte
// encoding every byte above ASCII is replaced; opml.Parse decodes the text, and
// refuses an encoding it does not know.
func checkOutline(src []byte) error {
	d := xml.NewDecoder(bytes.NewReader(src))
	d.CharsetReader = func(_ string, r io.Reader) (io.Reader, error) {
		b, err := io.ReadAll(r)
		for i := range b {
			if b[i] >= utf8.RuneSelf {
				b[i] = '?'
			}
		}
		return bytes.NewReader(b), err
	}
	depth, roots, body := 0, 0, false
	for {
		t, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		switch t := t.(type) {
		case xml.StartElement:
			if depth == 0 {
				if t.Name.Local != "opml" {
					return errors.New("it is not an OPML outline")
				}
				roots++
			}
			body = body || depth == 1 && t.Name.Local == "body"
			depth++
		case xml.EndElement:
			depth--
		}
	}
	if roots != 1 || !body {
		return errors.New("it is not an OPML outline with a body")
	}
	return nil
}

// outlineEntries reads an OPML outline from any program. A headline with
// nothing under it is a bookmark when its url, or else its htmlUrl, is a web
// address; a headline with sub-heads is a folder.
func outlineEntries(src []byte) ([]Entry, int, error) {
	if err := checkOutline(src); err != nil {
		return nil, 0, fmt.Errorf("%w: %s", ErrImportOPML, err)
	}
	doc, err := opml.Parse(src)
	if err != nil {
		return nil, 0, fmt.Errorf("%w: %s", ErrImportOPML, err)
	}
	var entries []Entry
	skipped := 0
	var walk func(list []*opml.Outline, path []string)
	walk = func(list []*opml.Outline, path []string) {
		for _, o := range list {
			if o == nil {
				continue
			}
			title := collapse(o.Text)
			if len(o.Outline) > 0 {
				inner := path
				if title != "" {
					inner = append(path[:len(path):len(path)], title)
				}
				walk(o.Outline, inner)
				continue
			}
			address := o.URL
			if address == "" {
				address = o.HTMLURL
			}
			if address == "" && o.XMLURL == "" {
				continue // a separator, an empty folder or a plain headline
			}
			if _, err := Normalize(address); err != nil {
				skipped++
				continue
			}
			e := Entry{Folder: path, Title: title, Address: address}
			if t, err := mail.ParseDate(o.Created); err == nil {
				e.Created = t.In(time.Local)
			}
			entries = append(entries, e)
		}
	}
	walk(doc.Body.Outline, nil)
	return entries, skipped, nil
}

/** Export gives a bookmarks file in a format: Markdown is the file as it is, OPML
 * holds its bookmarks, folders and dates, in the file's order (cmarkbrowser
 * DR-0014 item 5).
 *
 * Parameters:
 *   list ([]byte) — the Markdown bookmarks file; may be empty
 *   format (Format) — what to give
 *
 * Returns:
 *   []byte — the exported file
 *   error — ErrFormat, or the OPML writer's error
 *
 * Example:
 *   out, err := bookmarks.Export(list, bookmarks.FormatOPML)
 */
func Export(list []byte, format Format) ([]byte, error) {
	switch format {
	case FormatMarkdown:
		return bytes.Clone(list), nil
	case FormatOPML:
	default:
		return nil, ErrFormat
	}
	doc := opml.New()
	doc.Head.Title = "Bookmarks"
	folders := map[string]*opml.Outline{}
	for _, b := range Parse(list).marks {
		in := &doc.Body.Outline
		for depth := range b.Folder {
			key := strings.Join(b.Folder[:depth+1], "\x00")
			f := folders[key]
			if f == nil {
				f = &opml.Outline{Text: b.Folder[depth]}
				folders[key] = f
				*in = append(*in, f)
			}
			in = &f.Outline
		}
		o := &opml.Outline{Text: b.Title, Type: "link", URL: b.Address}
		if d, err := time.Parse("2006-01-02", b.Date); err == nil {
			o.Created = d.Add(12 * time.Hour).Format(outlineDate)
		}
		*in = append(*in, o)
	}
	return opml.MarshalIndent(doc)
}
