// Package bbsync carries out a sync of the bookmarks file with BonBon's
// (cmarkbrowser DR-0008): it reads the two files and the snapshot of their last
// sync, shows what would change, and writes. The comparison itself is
// bookmarks.Compare. The command line and the menu both use it.
package bbsync

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/rsdoiel/cmarkbrowser/internal/bookmarks"
	"github.com/rsdoiel/cmarkbrowser/internal/config"
)

// The ways a sync stops.
var (
	ErrMissing = errors.New("missing")
	ErrData    = errors.New("cannot be read")
	ErrWrite   = errors.New("cannot write")
	ErrChanged = errors.New("changed since the preview, so nothing was written; sync again")
	ErrRunning = errors.New("BonBon is running and its file needs a change, so nothing was written; quit BonBon and sync again")
)

// keep is how many backups of each file are kept.
const keep = 10

/** Pair names the two files of a sync and where its memory is kept.
 *
 * Fields:
 *   Markdown (string) — the bookmarks file
 *   Default (bool) — Markdown is the file in cmarkbrowser's directory, which
 *     a first sync may make
 *   BonBon (string) — BonBon's bookmarks.opml, which is never made
 *   StateDir (string) — where snapshots and backups are
 *
 * Example:
 *   p := bbsync.Pair{Markdown: "bookmarks.md", BonBon: opml, StateDir: dir}
 */
type Pair struct {
	Markdown string
	Default  bool
	BonBon   string
	StateDir string
}

/** PairFor says which files a sync works on (DR-0008, items 1, 5 and 23). In a
 * workspace BonBon's file must be named, so that the workspace's bookmarks and
 * the person's own are not copied into each other (DR-0010, item 5).
 *
 * Parameters:
 *   c (config.Config) — the configuration file's settings
 *
 * Returns:
 *   Pair — the files
 *   error — wraps config.ErrConfig: no home directory, or a workspace that
 *     does not name BonBon's file
 *
 * Example:
 *   p, err := bbsync.PairFor(c)
 */
func PairFor(c config.Config) (Pair, error) {
	conf, err := config.Path()
	if err != nil {
		return Pair{}, fmt.Errorf("%w: there is no directory for the files: %s", config.ErrConfig, err)
	}
	dir := filepath.Dir(conf)
	if c.BonBon == "" && config.InWorkspace() {
		_, from := config.Dir()
		return Pair{}, fmt.Errorf("%w: this is a workspace (%s); to sync it, set bonbon-bookmarks in %s", config.ErrConfig, from, conf)
	}
	p := Pair{Markdown: config.File(c.Bookmarks, "bookmarks.md"), BonBon: c.BonBon, StateDir: filepath.Join(dir, "sync")}
	p.Default = c.Bookmarks == "" && p.Markdown == filepath.Join(dir, "bookmarks.md")
	if p.BonBon == "" {
		base, err := os.UserConfigDir() // where BonBon keeps its own
		if err != nil {
			return Pair{}, fmt.Errorf("%w: bonbon-bookmarks is not set: %s", config.ErrConfig, err)
		}
		p.BonBon = filepath.Join(base, "BonBon", "bookmarks.opml")
	}
	return p, nil
}

// snapshot is the file that remembers a pair's last sync.
type snapshot struct {
	Markdown string `json:"markdown"`
	BonBon   string `json:"bonbon"`
	bookmarks.Snapshot
}

/** Session is a pair that has been read.
 *
 * Example:
 *   s, err := bbsync.Open(p)
 *   plan, err := s.Compare(time.Now(), false)
 *   fmt.Print(s.Preview(plan))
 *   err = s.Write(plan, time.Now(), bbsync.Detect)
 */
type Session struct {
	pair   Pair
	md, bb []byte
	fresh  bool // there is no bookmarks file yet
	last   *bookmarks.Snapshot
	memory string // the snapshot's file
	rename func(from, to string) error
}

func absolute(path string) string {
	if a, err := filepath.Abs(path); err == nil {
		return a
	}
	return path
}

func hashed(parts ...string) string {
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return fmt.Sprintf("%x", sum[:8])
}

func read(path, what string) ([]byte, error) {
	b, err := os.ReadFile(path)
	switch {
	case err == nil:
		return b, nil
	case errors.Is(err, fs.ErrNotExist):
		return nil, fmt.Errorf("%s %s is %w", what, path, ErrMissing)
	case errors.Is(err, fs.ErrPermission):
		return nil, fmt.Errorf("%s: %w", what, err)
	}
	return nil, fmt.Errorf("%s %s %w: %s", what, path, ErrData, err)
}

/** Open reads the pair and the snapshot of its last sync. It writes nothing.
 * A file that is missing or cannot be read stops the sync; only the default
 * bookmarks file, never synchronized, may be missing (DR-0008, items 1, 11).
 *
 * Parameters:
 *   p (Pair) — the files
 *
 * Returns:
 *   *Session — what was read
 *   error — wraps ErrMissing, ErrData (also for a snapshot that cannot be read,
 *     and a bookmarks file emptied since the last sync) or fs.ErrPermission
 *
 * Example:
 *   s, err := bbsync.Open(p)
 */
func Open(p Pair) (*Session, error) {
	s := &Session{pair: p, rename: os.Rename}
	var err error
	if s.bb, err = read(p.BonBon, "BonBon's bookmarks file"); err != nil {
		return nil, err
	}
	if _, err := bookmarks.ReadOutline(s.bb); err != nil {
		return nil, fmt.Errorf("%s %w: %w", p.BonBon, ErrData, err)
	}
	// The pair is known by its paths: a moved or renamed file starts afresh.
	s.memory = filepath.Join(p.StateDir, hashed(absolute(p.Markdown), absolute(p.BonBon))+".json")
	b, err := os.ReadFile(s.memory)
	switch {
	case err == nil:
		var m snapshot
		if err := json.Unmarshal(b, &m); err != nil {
			return nil, fmt.Errorf("the memory of the last sync %s %w: %s", s.memory, ErrData, err)
		}
		s.last = &m.Snapshot
	case errors.Is(err, fs.ErrNotExist), errors.Is(err, syscall.ENOTDIR):
	default:
		return nil, fmt.Errorf("the memory of the last sync: %w", err)
	}
	s.md, err = read(p.Markdown, "the bookmarks file")
	if err != nil {
		_, there := os.Lstat(p.Markdown) // a link to nothing is not a file to make
		if !errors.Is(err, ErrMissing) || !p.Default || s.last != nil || there == nil {
			return nil, err
		}
		s.fresh = true
		return s, nil
	}
	if !utf8.Valid(s.md) || bytes.IndexByte(s.md, 0) >= 0 {
		return nil, fmt.Errorf("the bookmarks file %s %w: it is not text", p.Markdown, ErrData)
	}
	if s.last != nil && len(s.last.Entries) > 0 && len(bytes.TrimSpace(s.md)) == 0 {
		return nil, fmt.Errorf("the bookmarks file %s %w: it is empty, and the last sync was not", p.Markdown, ErrData)
	}
	return s, nil
}

/** Compare works out the sync, as bookmarks.Compare does. It writes nothing.
 *
 * Example:
 *   plan, err := s.Compare(time.Now(), false)
 */
func (s *Session) Compare(now time.Time, restore bool) (*bookmarks.Plan, error) {
	return bookmarks.Compare(s.md, s.bb, s.last, now, restore)
}

/** Changed says which files a plan writes.
 *
 * Example:
 *   markdown, bonbon := s.Changed(plan)
 */
func (s *Session) Changed(p *bookmarks.Plan) (markdown, bonbon bool) {
	return !bytes.Equal(s.md, p.Markdown), !bytes.Equal(s.bb, p.BonBon)
}

// safe removes what could steer a terminal from text read from a file.
func safe(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			return '\uFFFD'
		}
		return r
	}, s)
}

/** Preview is a plan as text: the files, then every change to each, with its
 * title, address and folder (DR-0008, items 4 and 7).
 *
 * Example:
 *   fmt.Print(s.Preview(plan))
 */
func (s *Session) Preview(p *bookmarks.Plan) string {
	var sb strings.Builder
	s.heading(&sb, p.Overwritten)
	for _, side := range []struct {
		side bookmarks.Side
		head string
	}{{bookmarks.Markdown, "the bookmarks file"}, {bookmarks.BonBon, "BonBon's file"}} {
		first := true
		for _, c := range p.Changes {
			if c.Side != side.side {
				continue
			}
			if first {
				fmt.Fprintf(&sb, "\nChanges to %s:\n", side.head)
				first = false
			}
			switch c.Op {
			case bookmarks.OpAdd:
				fmt.Fprintf(&sb, "  add     \"%s\"", safe(c.Title))
			case bookmarks.OpDelete:
				fmt.Fprintf(&sb, "  delete  \"%s\"", safe(c.Title))
			case bookmarks.OpRetitle:
				fmt.Fprintf(&sb, "  rename  \"%s\" to \"%s\"", safe(c.Was), safe(c.Title))
			}
			if len(c.Folder) > 0 {
				fmt.Fprintf(&sb, " in %s", safe(strings.Join(c.Folder, " / ")))
			}
			fmt.Fprintf(&sb, "\n          %s\n", safe(c.Address))
			switch c.Why {
			case bookmarks.TitleConflict:
				sb.WriteString("          the titles differ: BonBon's title is taken\n")
			case bookmarks.EditWon:
				sb.WriteString("          renamed on one side and gone from the other: it is kept\n")
			}
			if c.Moved {
				sb.WriteString("          perhaps a move: both entries are kept\n")
			}
		}
	}
	return sb.String()
}

// heading names the two files, and says when BonBon saved over the last sync.
func (s *Session) heading(sb *strings.Builder, overwritten bool) {
	which := "a local file, not the default"
	switch {
	case s.fresh:
		which = "the default file, to be made"
	case s.pair.Default:
		which = "the default file"
	}
	fmt.Fprintf(sb, "Bookmarks file: %s (%s)\nBonBon's file:  %s\n", safe(s.pair.Markdown), which, safe(s.pair.BonBon))
	if overwritten {
		sb.WriteString("\nEverything the last sync added to BonBon's file is gone: BonBon probably\nsaved over it.\n")
	}
}

/** SavedOver is what is shown before the question asked when BonBon saved over
 * the last sync (DR-0008, item 12): the files, the bookmarks that are gone, and
 * what each answer does. No change is listed until one is chosen, so that none
 * reads as already proposed.
 *
 * Returns:
 *   string — the text; for a plan with Overwritten set
 *
 * Example:
 *   if plan.Overwritten { fmt.Print(s.SavedOver()) }
 */
func (s *Session) SavedOver() string {
	var sb strings.Builder
	s.heading(&sb, true)
	sb.WriteString("\nGone from BonBon's file:\n")
	if s.last != nil {
		for _, k := range s.last.AddedToBonBon {
			fmt.Fprintf(&sb, "  \"%s\"", safe(k.Title))
			if len(k.Folder) > 0 {
				fmt.Fprintf(&sb, " in %s", safe(strings.Join(k.Folder, " / ")))
			}
			fmt.Fprintf(&sb, "\n          %s\n", safe(k.Address))
		}
	}
	sb.WriteString("\nr  restore: add them to BonBon's file again; they stay in the bookmarks file\n" +
		"d  delete: take them out of the bookmarks file too\n" +
		"Either way every change is listed before anything is written.\n")
	return sb.String()
}

// unchanged says whether the files are still as they were read.
func (s *Session) unchanged() error {
	for _, f := range []struct {
		path    string
		was     []byte
		missing bool
	}{{s.pair.Markdown, s.md, s.fresh}, {s.pair.BonBon, s.bb, false}} {
		b, err := os.ReadFile(f.path)
		if f.missing && errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if f.missing || err != nil || !bytes.Equal(b, f.was) {
			return fmt.Errorf("%s %w", f.path, ErrChanged)
		}
	}
	return nil
}

// staged is a file written beside the one it will replace.
type staged struct{ temp, target string }

// stage writes data to a new file beside path, with the mode path has, else
// mode. A symbolic link is followed, so that it stays one.
func stage(path string, data []byte, mode fs.FileMode) (staged, error) {
	target := path
	if t, err := filepath.EvalSymlinks(path); err == nil {
		target = t
		fi, err := os.Stat(t)
		if err != nil {
			return staged{}, err
		}
		mode = fi.Mode().Perm()
	}
	f, err := os.CreateTemp(filepath.Dir(target), "."+filepath.Base(target)+".*")
	if err != nil {
		return staged{}, err
	}
	_, err = f.Write(data)
	err = errors.Join(err, f.Chmod(mode), f.Sync(), f.Close())
	if err != nil {
		os.Remove(f.Name())
		return staged{}, err
	}
	return staged{f.Name(), target}, nil
}

// backup copies what a file held and drops the oldest copies past keep.
func (s *Session) backup(path string, data []byte, now time.Time) error {
	dir := filepath.Join(s.pair.StateDir, "backups", hashed(absolute(path)))
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	name := filepath.Join(dir, filepath.Base(path)+"."+now.UTC().Format("20060102T150405.000000000Z"))
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	for n := 1; errors.Is(err, fs.ErrExist) && n < 100; n++ {
		f, err = os.OpenFile(fmt.Sprintf("%s-%02d", name, n), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	}
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err := errors.Join(err, f.Sync(), f.Close()); err != nil {
		return err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil // the copy is made; pruning waits
	}
	var old []string
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), filepath.Base(path)+".") {
			old = append(old, e.Name())
		}
	}
	slices.Sort(old)
	for _, n := range old[:max(0, len(old)-keep)] {
		os.Remove(filepath.Join(dir, n))
	}
	return nil
}

/** Write writes a plan (DR-0008, items 9, 22 and 23). Both files are read
 * again and must be as they were; each that changes is backed up and replaced
 * by rename; the snapshot is saved after both. When BonBon's file cannot be
 * replaced the bookmarks file is put back. A plan with no changes saves only
 * the snapshot.
 *
 * Parameters:
 *   p (*bookmarks.Plan) — from Compare
 *   now (time.Time) — the time in the backups' names
 *   bonbon (func() State) — asked only when BonBon's file changes
 *
 * Returns:
 *   error — wraps ErrChanged, ErrRunning or ErrWrite
 *
 * Example:
 *   err := s.Write(plan, time.Now(), bbsync.Detect)
 */
func (s *Session) Write(p *bookmarks.Plan, now time.Time, bonbon func() State) (err error) {
	if err := s.unchanged(); err != nil {
		return err
	}
	md, bb := s.Changed(p)
	if bb && bonbon() == Running {
		return ErrRunning
	}
	failed := func(err error) error { return fmt.Errorf("%w, so nothing was changed: %w", ErrWrite, err) }
	if err := os.MkdirAll(s.pair.StateDir, 0o700); err != nil {
		return failed(err)
	}
	if s.fresh && md {
		if err := os.MkdirAll(filepath.Dir(s.pair.Markdown), 0o700); err != nil {
			return failed(err)
		}
	}

	// Everything is written beside its place before anything is replaced.
	var temps []staged
	defer func() {
		for _, t := range temps {
			os.Remove(t.temp) // gone already when it was renamed
		}
	}()
	prepare := func(path string, data []byte, mode fs.FileMode) (staged, error) {
		t, err := stage(path, data, mode)
		if err == nil {
			temps = append(temps, t)
		}
		return t, err
	}
	var files []staged
	for _, f := range []struct {
		changes      bool
		missing      bool
		path         string
		was, becomes []byte
	}{{md, s.fresh, s.pair.Markdown, s.md, p.Markdown}, {bb, false, s.pair.BonBon, s.bb, p.BonBon}} {
		if !f.changes {
			continue
		}
		t, err := prepare(f.path, f.becomes, 0o644)
		if err != nil {
			return failed(err)
		}
		if !f.missing {
			if err := s.backup(f.path, f.was, now); err != nil {
				return failed(err)
			}
		}
		files = append(files, t)
	}
	b, err := json.MarshalIndent(snapshot{absolute(s.pair.Markdown), absolute(s.pair.BonBon), p.Snapshot}, "", "  ")
	if err != nil {
		return failed(err)
	}
	memory, err := prepare(s.memory, append(b, '\n'), 0o600)
	if err != nil {
		return failed(err)
	}

	for i, f := range files {
		err := s.rename(f.temp, f.target)
		if err == nil {
			continue
		}
		if i == 0 {
			return failed(err)
		}
		// the bookmarks file went first: put it back
		back := files[0].target
		var undo error
		if s.fresh {
			undo = os.Remove(back)
		} else if t, e := prepare(back, s.md, 0o644); e != nil {
			undo = e
		} else {
			undo = s.rename(t.temp, t.target)
		}
		if undo != nil {
			return fmt.Errorf("%w: %w; %s could not be put back (%s): its copy is under %s", ErrWrite, err, back, undo, s.pair.StateDir)
		}
		return failed(err)
	}
	if err := s.rename(memory.temp, memory.target); err != nil {
		return fmt.Errorf("%w the memory of this sync, though the files were written: %w", ErrWrite, err)
	}
	return nil
}
