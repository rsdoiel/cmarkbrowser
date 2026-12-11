%cmarkbrowser-bookmarks(7) user manual | version 0.0.9 c3b715c
% R. S. Doiel
% 2026-12-11

# NAME

cmarkbrowser-bookmarks — bookmarks and history

# DESCRIPTION

m adds the page being shown to a bookmarks file and B opens it. The file is
ordinary Markdown: bookmarks.md in cmarkbrowser's directory (see
cmarkbrowser-config(7); it is made when first needed, readable only by you), or
the file the bookmarks key of the configuration file names. When B shows it,
the status line says why that file: from the bookmarks key, from
CMARKBROWSER_DIR, from ./.cmarkbrowser or from the default directory.
It is a list with a link and the date for each page, created with a
"# Bookmarks" heading when it is missing; m only adds to it, and a page already
in it is not added twice. Open it with B, or give it as the
argument, and follow its links like any page; b comes back to it.

# EDITING

Bookmarks, Edit Bookmarks, or e on the bookmarks page, opens a copy of the file
in your text editor. When you leave the editor, the bookmarks added, retitled
and removed are listed and you are asked whether to take the copy. y replaces
the bookmarks file. n or Esc leaves it as it was and keeps your copy beside it,
named bookmarks-edited.md (then -1, -2), and the status line says where. A copy
you did not change is removed without a question. If the bookmarks file changed
while you were editing, it is not overwritten and the copy is kept.

To change one bookmark, show your bookmarks, focus it with Tab and choose
Bookmarks, Edit This Bookmark. Tab moves between its label and its address,
Enter saves and Esc abandons. A new address syncs with BonBon as one bookmark
deleted and another added.

Every page shown is recorded in a history file: history.md in cmarkbrowser's
directory, or the file the history key of the configuration file names. It is newest
first: a list with a link and the date and time, and an address visited again
moves to the top. The list keeps the 500 latest. H opens it as a page, and with no URL on the command line
cmarkbrowser starts from it, so you can click to where you left off. The file is
rewritten by cmarkbrowser; keep notes elsewhere.

With no URL and no history yet, or history: off, cmarkbrowser starts on a
welcome page built into the program. It says how to open the menus, lists a few
keys and has some links to follow. Nothing is fetched until you follow one, and
the page is not recorded in history. It can be saved with File, Save As.

history: off in the configuration file records nothing; dump never records. The
session history (b and f) is kept in memory either way.
Local pages are never recorded and cannot be bookmarked.

A bookmarks.md or history.md in the working directory is not used unless a key
names it. When one is there, a note says which file is in use instead.

# SYNCHRONIZING WITH BONBON

cmarkbrowser sync-bookmarks keeps the bookmarks file and BonBon's
bookmarks.opml the same, when you ask. BonBon's file is BonBon/bookmarks.opml
under the system's configuration directory, or the one the bonbon-bookmarks key
names; it is never made. In a workspace (see cmarkbrowser-config(7)) there is no
default: until the bonbon-bookmarks key names BonBon's file, sync-bookmarks
stops (exit 78) and the menu row is greyed. A preview names both files and lists every addition,
new title and deletion, with title, address and folder. One yes applies the
whole plan; anything else changes nothing. With no terminal the preview is
printed and nothing is written.

In the bookmarks file a list item that starts with a web link is a bookmark,
and a list item that is not one, with bookmarks nested under it, is a folder.
Headings make no folders. Other text is left as written. Deleting a bookmark
removes its line, or only the link when the line says more; a list nested
under it moves up a level. BonBon's file is an OPML outline that can be nested
as deeply as you like; a headline with sub-heads, a folder in BonBon's menu,
arrives as a nested list under an item with its text. A flat list stays flat.

A bookmark is known by its folder and address, and only its title is edited.
The first sync combines the two files and deletes nothing, and so does the
first after a file was moved or renamed. Later ones carry deletions across. If
both titles changed, BonBon's is taken; a new title wins over a deletion; a
move is a deletion and an addition. A second copy of an address in one folder
is not copied, and deleting the address on the other side removes every copy.
When all that the last sync added to BonBon is gone, BonBon probably saved over
it. What is gone is listed and you are asked to restore it, delete it from the
bookmarks file too, or cancel; the changes are listed after you choose.
Restoring adds it to BonBon's file again.

BonBon writes its whole file from memory, so quit it first. If it is found
running and its file needs a change, nothing is written. It looks on Linux and
macOS; where it cannot tell, such as on Windows, the question asks you. Both
files are read again before writing, each changed one is backed up and
replaced, and if BonBon's cannot be written the bookmarks file is put back.
BonBon's file may be UTF-8, ISO-8859-1, US-ASCII or windows-1252, and is
written back as UTF-8. Writing BonBon's file drops its saved cursor position; if anything else in it
would be lost, nothing is changed. The memory of each sync and the last 10
backups of each file are in the sync folder of cmarkbrowser's directory,
readable only by you. A bookmarks file emptied since the last sync stops it.

In the browser the Bookmarks menu's Sync with BonBon does the same: the
preview takes the page's place, y applies it, n, q or Esc closes it with nothing
changed, and after a save over the last sync r restores and d deletes. A
bookmarks page on screen is read again afterwards.

# IMPORT AND EXPORT

cmarkbrowser import-bookmarks FILE, or File, Import Bookmarks, adds the
bookmarks of another list to yours. cmarkbrowser export-bookmarks FILE, or
File, Export Bookmarks, writes yours out. The name's extension gives the
format: .md, .markdown or .opml.

An import only adds. It keeps folders, and skips an address already in your
list, in any folder, or met twice in the file read. An address that is not http
or https is skipped and counted. In OPML a headline with no url is read from
its htmlUrl, as feed readers write it. The new ones go after the ones already
in their folder. An OPML file may be UTF-8, ISO-8859-1, US-ASCII or
windows-1252, as its XML declaration says.

An export to Markdown is the bookmarks file as it is. An export to OPML holds
the bookmarks, their folders and dates, not the other text of the file. The verb
never replaces a file; the menu asks first. With no FILE the verb prints the
Markdown, and with -opml it prints OPML; -opml with a FILE is a usage error.

Imported bookmarks reach BonBon at the next sync, as additions.

# BOOKMARKS INDEX SET

The Bookmarks menu's Build Bookmarks Index Set makes the index set named bookmarks
from every web link in the bookmarks file, links in notes included, so that a
search finds the text of the pages. Only the linked page is read. It runs in
the background, at the pace of F, and only when asked. A host that says to stop
is asked nothing more while the others are read, and a page that fails is
missing until a later build. It is built from one file: to use another,
run cmarkfind indexer delete bookmarks first. The row is greyed when there is
no bookmarks file or the index file is off. It is also greyed when cmarkbrowser
is in a workspace and cmarkfind is not: the index set would replace the one made from
your own bookmarks. Give the workspace a cmarkfind of its own (cmarkfind init
in .cmarkfind).

# SEE ALSO

cmarkbrowser(1), cmarkbrowser-reading(7), cmarkbrowser-search(7),
cmarkbrowser-local(7)
