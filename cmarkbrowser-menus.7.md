%cmarkbrowser-menus(7) user manual | version 0.0.6 33cc34a
% R. S. Doiel
% 2026-12-01

# NAME

cmarkbrowser-menus — the menu bar and its keys

# DESCRIPTION

The footer reads ": menu  ? help  q quit". : opens the menu bar, and Alt with a
letter opens one menu: Alt+F File, Alt+E Edit, Alt+S Search, Alt+G Go, Alt+H
Help. Left and Right (or Tab and Shift+Tab) move between menus, Up and Down
move between rows, Enter runs the row and Esc closes the menu. Each row has a
mnemonic letter: press it to run the row. Right
opens a submenu and Left closes it. A row runs the key it shows, so a menu is
only another way to press it.

A row that does not apply is greyed, with the reason beside it: no previous
page, no search yet, the index file is off, this site publishes no index, and so on.

File
: Open Address (o), Bookmark This Page (m), Sync Bookmarks with BonBon, Build
  Index Set from This Site (F), Build Bookmarks Index Set, Quit (q). See
  cmarkbrowser-bookmarks(7) for the two bookmarks rows.

Edit
: Edit This Page (e). Select, Copy and Copy as Link are planned.

Search
: Search (S), Find in This Page (/), Next Match (n), Previous Match (N), and
  the Indexer submenu: Download Index Set, Reference Index Set, Refresh Index Set,
  Refresh All Index Sets, Replace Index Set, Delete Index Set and Index Sets. See
  cmarkbrowser-search(7) and cmarkbrowser-db(7).

Go
: Back (b), Forward (f), Previous Page ([), Next Page (]), Bookmarks (B) and
  History (H).

Help
: Keys (?), License and About cmarkbrowser. Keys lists every menu and the keys
  that are not in a menu; License and About are shown in place of the page and
  Esc returns to it.

# SEE ALSO

cmarkbrowser(1), cmarkbrowser-reading(7), cmarkbrowser-search(7)
