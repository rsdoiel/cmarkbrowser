package cli

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"

	"github.com/rsdoiel/cmarkbrowser/internal/bbsync"
	"github.com/rsdoiel/cmarkbrowser/internal/bookmarks"
	"github.com/rsdoiel/cmarkbrowser/internal/config"
	"github.com/rsdoiel/cmarkbrowser/internal/safe"
	"github.com/rsdoiel/markdownweb/page"
)

// readInput reads a file a verb cannot do without: a missing one is exit 66.
func readInput(path string) ([]byte, error) {
	b, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrPermission) {
		err = fmt.Errorf("%w: %v", page.ErrNoInput, err)
	}
	return b, err
}

// runImport is cmarkbrowser import-bookmarks FILE (cmarkbrowser DR-0014).
func runImport(cfg config.Config, args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 {
		return fail(stderr, fmt.Errorf("%w: import-bookmarks needs one file", ErrUsage))
	}
	format, err := bookmarks.FormatOf(args[0])
	if err != nil {
		return fail(stderr, err)
	}
	src, err := readInput(args[0])
	if err != nil {
		return fail(stderr, err)
	}
	path := config.File(cfg.Bookmarks, "bookmarks.md")
	list, err := readInput(path)
	if _, serr := os.Stat(path); err != nil && !errors.Is(serr, fs.ErrNotExist) {
		return fail(stderr, err)
	}
	r, err := bookmarks.Import(list, src, format)
	if err != nil {
		return fail(stderr, fmt.Errorf("%s: %w", args[0], err))
	}
	if r.Added > 0 {
		err := config.MakeParent(path)
		if err == nil {
			err = bookmarks.Replace(path, r.Data)
		}
		if err != nil {
			if !errors.Is(err, fs.ErrPermission) {
				err = fmt.Errorf("%w: %v", bbsync.ErrWrite, err)
			}
			return fail(stderr, err)
		}
	}
	fmt.Fprintf(stdout, "%s: added %d, already there %d, skipped %d (no web address)\n", safe.Line(path), r.Added, r.Duplicate, r.Skipped)
	return ExitOK
}

// runExport is cmarkbrowser export-bookmarks [-opml] [FILE]. With no FILE it
// prints; a FILE is never replaced.
func runExport(cfg config.Config, args []string, asOPML bool, stdout, stderr io.Writer) int {
	format := bookmarks.FormatMarkdown
	switch {
	case len(args) > 1 || (len(args) == 1 && args[0] == ""):
		return fail(stderr, fmt.Errorf("%w: export-bookmarks takes at most one file", ErrUsage))
	case len(args) == 1 && asOPML:
		return fail(stderr, fmt.Errorf("%w: -opml is for printing; a file's name gives its format", ErrUsage))
	case asOPML:
		format = bookmarks.FormatOPML
	case len(args) == 1:
		var err error
		if format, err = bookmarks.FormatOf(args[0]); err != nil {
			return fail(stderr, err)
		}
	}
	list, err := readInput(config.File(cfg.Bookmarks, "bookmarks.md"))
	if err != nil {
		return fail(stderr, err)
	}
	out, err := bookmarks.Export(list, format)
	if err != nil {
		return fail(stderr, err)
	}
	if len(args) == 0 {
		text := string(out)
		if isTerminal(stdout) {
			text = safe.Text(text) // a pipe gets the file as it is
		}
		fmt.Fprint(stdout, text)
		return ExitOK
	}
	if err := writeNew(args[0], out); err != nil {
		if !errors.Is(err, fs.ErrPermission) {
			err = fmt.Errorf("%w: %v", ErrCantCreate, err)
		}
		return fail(stderr, err)
	}
	n := len(bookmarks.Parse(list).Bookmarks())
	noun := "bookmarks"
	if n == 1 {
		noun = "bookmark"
	}
	fmt.Fprintf(stdout, "wrote %d %s to %s\n", n, noun, safe.Line(args[0]))
	return ExitOK
}

// writeNew writes a file that is not there yet.
func writeNew(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(path) // never leave half a file
	}
	return err
}
