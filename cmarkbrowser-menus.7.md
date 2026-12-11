%cmarkbrowser-menus(7) user manual | version 0.0.9 ed81509
% R. S. Doiel
% 2026-12-11

# NAME

cmarkbrowser-menus — the menu bar and its keys

# DESCRIPTION

The footer reads: menu ":"  help "?"  quit "q". : opens the menu bar, and Alt
with a letter opens one menu: Alt+F File, Alt+E Edit, Alt+V View, Alt+H
History, Alt+B Bookmarks, Alt+S Search, Alt+P Help. Left and Right (or Tab and
Shift+Tab) move between menus, Up and Down move between rows, Enter runs the row
and Esc closes the menu. Each row has a mnemonic letter: press it to run the
row. Right opens a submenu and Left closes it. A row runs the key it shows, so a
menu is only another way to press it. A window too narrow for every name shows
those around the open menu, with … where some are left out.

q closes a submenu or a menu, and in the File menu quits. In help, About,
License and Index Sets it closes the view, and in the sync preview it cancels.
On the bookmarks and history pages it goes back, and quits when there is nowhere
to go back to; the footer then says back "q". In a prompt it is a letter.
Ctrl+C always quits.

A row that does not apply is greyed, with the reason beside it: no previous
page, no search yet, the index file is off, this site publishes no index, and so on.

File
: Open URL (o), Open Local File, Open Recent, Save As, Import Bookmarks,
  Export Bookmarks and Quit (q).
  Open Local File takes a typed path: ~ is your home directory, Tab completes
  names, and a folder opens at its index.md. The file is a site of its own, as
  on the command line (see cmarkbrowser-local(7)). Open Recent lists History,
  then the ten web pages last visited, run by 1 to 9 and 0; with no history it
  is not there. Save As writes the page's Markdown, front matter included, to
  a path you type, and asks before replacing a file. It is greyed on a reader
  view, an image or file, and a source too big to have been read whole. XML and
  text are saved as shown, without control characters. Import Bookmarks and
  Export Bookmarks each ask for a path; Export asks before replacing a file and
  is greyed until there are bookmarks (see cmarkbrowser-bookmarks(7)).

Edit
: Edit This Page (e), Find in This Page (/), Next Match (n) and Previous Match
  (N). Select, Copy and Copy as Link are planned.

View
: Reload fetches the page again, at the same place and in the same history
  entry; if that fails the page stays. View Source shows its Markdown, front
  matter included, with control characters written as ^X; q, Esc or the same row
  shows the page again. It is not in the history, and a reader view has none.

History
: Back (b), Forward (f), Previous Page ([), Next Page (]) and Full History (H).

Bookmarks
: Add Bookmark (m), Show Bookmarks (B), Edit This Bookmark, Edit Bookmarks, your
  bookmarks, Sync with BonBon and Build Bookmarks Index Set. The bookmarks stand in the order of the file, a
  nested list as a submenu. The first ten rows of a list run by 1 to 9 and 0,
  the rest by Up, Down and Enter; Left or q closes one level. A menu taller than
  the window scrolls. See cmarkbrowser-bookmarks(7).

Search
: Search (S) and the Indexer submenu: Build Index Set from This Site (F),
  Download Index Set, Reference Index Set, Refresh Index Set, Refresh All Index
  Sets, Replace Index Set, Delete Index Set and Index Sets. See
  cmarkbrowser-search(7) and cmarkbrowser-db(7).

Help
: Keys (?), License and About cmarkbrowser. Keys lists every menu and the keys
  that are not in a menu; License and About are shown in place of the page.

# SEE ALSO

cmarkbrowser(1), cmarkbrowser-reading(7), cmarkbrowser-search(7)
