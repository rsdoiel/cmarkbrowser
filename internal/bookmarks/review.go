package bookmarks

import (
	"slices"
	"strings"
)

/** Retitled is a bookmark whose title changed: as it was and as it is. */
type Retitled struct{ Old, New Bookmark }

/** Differences says what an edit of a bookmarks file changed. A bookmark is
 * known by its folder and address, as for sync (DR-0008), so one that moved or
 * has a new address is removed and added. Order, dates and other text are not
 * compared.
 *
 * Parameters:
 *   before ([]Bookmark) — the bookmarks of the file as it was
 *   after ([]Bookmark) — as it is now
 *
 * Returns:
 *   added ([]Bookmark) — in the order of after
 *   retitled ([]Retitled) — in the order of after
 *   removed ([]Bookmark) — in the order of before
 *
 * Example:
 *   added, retitled, removed := bookmarks.Differences(bookmarks.Parse(a).Bookmarks(), bookmarks.Parse(b).Bookmarks())
 */
func Differences(before, after []Bookmark) (added []Bookmark, retitled []Retitled, removed []Bookmark) {
	id := func(b Bookmark) string { return strings.Join(b.Folder, "\x00") + "\x01" + b.Address }
	left := map[string][]int{} // what is not yet matched in before
	for i, b := range before {
		left[id(b)] = append(left[id(b)], i)
	}
	// take matches one bookmark of before that has b's folder and address
	take := func(b Bookmark, fits func(Bookmark) bool) (Bookmark, bool) {
		l := left[id(b)]
		at := slices.IndexFunc(l, func(i int) bool { return fits(before[i]) })
		if at < 0 {
			return Bookmark{}, false
		}
		old := before[l[at]]
		left[id(b)] = slices.Delete(l, at, at+1)
		return old, true
	}
	var rest []Bookmark
	for _, b := range after { // the unchanged first, so a copy is not taken for a retitling
		if _, ok := take(b, func(o Bookmark) bool { return o.Title == b.Title }); !ok {
			rest = append(rest, b)
		}
	}
	for _, b := range rest {
		if old, ok := take(b, func(Bookmark) bool { return true }); ok {
			retitled = append(retitled, Retitled{old, b})
		} else {
			added = append(added, b)
		}
	}
	for i, b := range before {
		if slices.Contains(left[id(b)], i) {
			removed = append(removed, b)
		}
	}
	return added, retitled, removed
}
