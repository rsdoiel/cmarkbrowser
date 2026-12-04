package bookmarks

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// Side names one of the two files of a sync.
type Side int

// The two sides.
const (
	Markdown Side = iota + 1
	BonBon
)

// Op is what a change does to its side.
type Op int

// The operations.
const (
	OpAdd Op = iota + 1
	OpRetitle
	OpDelete
)

// Why marks a change that settles a disagreement.
type Why int

// The reasons.
const (
	TitleConflict Why = iota + 1 // both titles differ; BonBon's is taken
	EditWon                      // renamed on one side, gone from the other
)

/** Change is one line of a sync preview.
 *
 * Fields:
 *   Side (Side) — the file that changes
 *   Op (Op) — an addition, a new title or a deletion
 *   Why (Why) — set when the change settles a disagreement
 *   Folder ([]string) — the folder path
 *   Title (string) — the title after the change; of the deleted bookmark
 *   Was (string) — the title before a new one
 *   Address (string) — the address
 *   Moved (bool) — an edit won against what may be a move, so two entries stay
 *
 * Example:
 *   for _, c := range plan.Changes { fmt.Println(c.Side, c.Op, c.Title) }
 */
type Change struct {
	Side                Side
	Op                  Op
	Why                 Why
	Folder              []string
	Title, Was, Address string
	Moved               bool // the address is also added in another folder
}

// Known is a bookmark as the last sync left it.
type Known struct {
	Folder  []string `json:"folder,omitempty"`
	Address string   `json:"address"`
	Title   string   `json:"title"`
}

/** Snapshot is what is remembered of a sync (DR-0008, item 10).
 *
 * Fields:
 *   Entries ([]Known) — the bookmarks both files held
 *   AddedToBonBon ([]Known) — what was last added to BonBon's file (item 12)
 *
 * Example:
 *   b, err := json.Marshal(plan.Snapshot)
 */
type Snapshot struct {
	Entries       []Known `json:"entries"`
	AddedToBonBon []Known `json:"addedToBonBon,omitempty"`
}

/** Plan is a sync worked out and not yet written.
 *
 * Fields:
 *   Changes ([]Change) — what the preview lists; empty when there is nothing to do
 *   Markdown, BonBon ([]byte) — the files as they would be; the bytes read
 *     for a file with no change
 *   Snapshot (Snapshot) — what to remember once both are written
 *   Overwritten (bool) — all that the last sync added to BonBon is gone: ask
 *     whether to restore, delete or cancel (item 12)
 *
 * Example:
 *   if len(plan.Changes) == 0 { fmt.Println("nothing to do") }
 */
type Plan struct {
	Changes          []Change
	Markdown, BonBon []byte // the files as they would be
	Snapshot         Snapshot
	Overwritten      bool // all the last sync added to BonBon is gone
}

/** Compare works out a sync of a Markdown bookmarks file and BonBon's file
 * (DR-0008, items 10 to 15). It writes nothing and reads no clock. A bookmark
 * is told by its folder and address, and its title is the only thing edited.
 * Deletions that bring a nested list up a level are made first, so that what
 * comes up is part of the same plan.
 *
 * Parameters:
 *   markdown ([]byte) — the bookmarks file
 *   outline ([]byte) — BonBon's file
 *   last (*Snapshot) — of the last sync of this pair; nil for none, and then
 *     nothing is deleted
 *   now (time.Time) — the date of what has none, in the zone dates are shown in
 *   restore (bool) — when BonBon saved over the last sync, add again rather
 *     than delete
 *
 * Returns:
 *   *Plan — the changes and the files they give
 *   error — wraps ErrOutline for a BonBon file that cannot be read, ErrEdit
 *     for a change that cannot be made safely
 *
 * Example:
 *   p, err := bookmarks.Compare(md, opml, last, time.Now(), false)
 */
func Compare(markdown, outline []byte, last *Snapshot, now time.Time, restore bool) (*Plan, error) {
	doc := Parse(markdown)
	bb, err := ReadOutline(outline)
	if err != nil {
		return nil, err
	}
	p := &Plan{}
	base := map[string]string{} // the titles of the last sync
	var watched []Known
	if last != nil {
		for _, k := range last.Entries {
			base[key(k.Folder, k.Address)] = collapse(k.Title)
		}
		watched = last.AddedToBonBon
		have := index(bb.marks)
		p.Overwritten = len(watched) > 0 && !slices.ContainsFunc(watched, func(k Known) bool {
			return len(have[key(k.Folder, k.Address)]) > 0
		})
		if p.Overwritten && restore {
			for _, k := range watched {
				delete(base, key(k.Folder, k.Address))
			}
		}
	}

	var work []step
	// Deletions are made first, Markdown's before BonBon's, and the files read
	// again: a deletion can bring up bookmarks, which change what is missing.
	for {
		work = differences(doc.marks, bb.marks, base)
		side := Markdown
		gone := deletions(work, side)
		if len(gone) == 0 {
			side = BonBon
			gone = deletions(work, side)
		}
		if len(gone) == 0 {
			break
		}
		var c Changes
		for _, w := range gone {
			c.Delete = append(c.Delete, w.at)
			p.Changes = append(p.Changes, w.Change)
		}
		if side == Markdown {
			out, err := doc.Apply(c)
			if err != nil {
				return nil, err
			}
			doc = Parse(out)
		} else {
			out, err := bb.Apply(c)
			if err != nil {
				return nil, err
			}
			if bb, err = ReadOutline(out); err != nil {
				return nil, err
			}
		}
	}

	edits := map[Side]*Changes{Markdown: {Retitle: map[int]string{}}, BonBon: {Retitle: map[int]string{}}}
	var sent []Known // added to BonBon
	for _, w := range work {
		c := edits[w.Side]
		if w.Op == OpRetitle {
			c.Retitle[w.at] = w.Title
		} else {
			e := Entry{Folder: w.Folder, Title: w.Title, Address: w.Address}
			if w.Side == Markdown {
				if t := bb.created[w.at]; !t.IsZero() {
					e.Created = t.In(now.Location())
				}
			} else {
				e.Created = now
				if d, err := time.ParseInLocation("2006-01-02", doc.marks[w.at].Date, now.Location()); err == nil {
					e.Created = d.Add(12 * time.Hour)
				}
				sent = append(sent, Known{Folder: w.Folder, Address: w.Address, Title: w.Title})
			}
			c.Add = append(c.Add, e)
		}
		p.Changes = append(p.Changes, w.Change)
	}
	pointOutMoves(p.Changes)
	if p.Markdown, err = doc.Apply(*edits[Markdown]); err != nil {
		return nil, err
	}
	if p.BonBon, err = bb.Apply(*edits[BonBon]); err != nil {
		return nil, err
	}

	// What both would hold is the snapshot. A difference left over would be
	// found again at the next sync, so it stops this one.
	final, err := ReadOutline(p.BonBon)
	if err != nil {
		return nil, err
	}
	mine := Parse(p.Markdown).marks
	ours, theirs := index(mine), index(final.marks)
	if len(ours) != len(theirs) {
		return nil, fmt.Errorf("%w: the two files would still differ, so nothing was changed", ErrEdit)
	}
	for i, b := range mine {
		k := key(b.Folder, b.Address)
		if ours[k][0] != i {
			continue
		}
		if len(theirs[k]) == 0 || shown(final.marks[theirs[k][0]]) != shown(b) {
			return nil, fmt.Errorf("%w: %q would still differ, so nothing was changed", ErrEdit, b.Title)
		}
		p.Snapshot.Entries = append(p.Snapshot.Entries, Known{Folder: b.Folder, Address: b.Address, Title: shown(b)})
	}
	if len(sent) == 0 { // keep watching what an earlier sync added
		for _, k := range watched {
			if len(theirs[key(k.Folder, k.Address)]) > 0 {
				sent = append(sent, k)
			}
		}
	}
	p.Snapshot.AddedToBonBon = sent
	return p, nil
}

// step is a change and the bookmark it starts from: the one that changes, or
// for an addition the one on the other side.
type step struct {
	Change
	at int
}

func key(folder []string, address string) string {
	return strings.Join(folder, "\x00") + "\x01" + address
}

// index lists where each bookmark is, copies in file order.
func index(marks []Bookmark) map[string][]int {
	m := map[string][]int{}
	for i, b := range marks {
		k := key(b.Folder, b.Address)
		m[k] = append(m[k], i)
	}
	return m
}

// shown is a title as compared: an empty one is the address.
func shown(b Bookmark) string {
	if b.Title == "" {
		return b.Address
	}
	return b.Title
}

// differences is what has to change for both sides to hold the same. Of two
// copies in one folder the first counts; a deletion takes all of them.
func differences(md, bb []Bookmark, base map[string]string) []step {
	ours, theirs := index(md), index(bb)
	var out []step
	change := func(side Side, op Op, why Why, at int, b Bookmark, title, was string) {
		out = append(out, step{Change{Side: side, Op: op, Why: why, Folder: b.Folder, Title: title, Was: was, Address: b.Address}, at})
	}
	oneSide := func(side, other Side, here []Bookmark, copies map[string][]int, i int) {
		b := here[i]
		k := key(b.Folder, b.Address)
		was, known := base[k]
		switch {
		case !known:
			change(other, OpAdd, 0, i, b, shown(b), "")
		case was != shown(b):
			change(other, OpAdd, EditWon, i, b, shown(b), "")
		default:
			for _, j := range copies[k] {
				change(side, OpDelete, 0, j, here[j], shown(here[j]), "")
			}
		}
	}
	for i, m := range md {
		k := key(m.Folder, m.Address)
		if ours[k][0] != i {
			continue
		}
		if len(theirs[k]) == 0 {
			oneSide(Markdown, BonBon, md, ours, i)
			continue
		}
		j := theirs[k][0]
		mine, its := shown(m), shown(bb[j])
		was, known := base[k]
		switch {
		case mine == its:
		case known && its == was:
			change(BonBon, OpRetitle, 0, j, bb[j], mine, its)
		case known && mine == was:
			change(Markdown, OpRetitle, 0, i, m, its, mine)
		default:
			change(Markdown, OpRetitle, TitleConflict, i, m, its, mine)
		}
	}
	for j, b := range bb {
		k := key(b.Folder, b.Address)
		if theirs[k][0] == j && len(ours[k]) == 0 {
			oneSide(BonBon, Markdown, bb, theirs, j)
		}
	}
	return out
}

func deletions(work []step, side Side) []step {
	return slices.DeleteFunc(slices.Clone(work), func(w step) bool { return w.Op != OpDelete || w.Side != side })
}

// pointOutMoves marks an edit that won where the address is also added in
// another folder: a move on one side and a rename on the other (item 14).
func pointOutMoves(changes []Change) {
	for i := range changes {
		if changes[i].Why != EditWon {
			continue
		}
		for j := range changes {
			if c := changes[j]; c.Op == OpAdd && c.Address == changes[i].Address && !slices.Equal(c.Folder, changes[i].Folder) {
				changes[i].Moved, changes[j].Moved = true, true
			}
		}
	}
}
