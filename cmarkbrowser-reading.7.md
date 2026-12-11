%cmarkbrowser-reading(7) user manual | version 0.0.8 6a35416
% R. S. Doiel
% 2026-12-10

# NAME

cmarkbrowser-reading — moving around a page and following links

# DESCRIPTION

cmarkbrowser fetches a page as Markdown, shows it in the terminal and follows
its links. It is modelled on Dave Winer's BonBon: HTML in a page is stripped, a
page cannot carry its own styling, and a site's table of contents is read from
/.well-known/toc.opml.

Tab and Shift-Tab move between links (the focused link's address is shown at
the bottom) and Enter follows it. Or type a link's number and press Enter. b and
f go back and forward. Esc undoes one thing at a time: a typed number, then a
page or search on its way, then the focus, then the search matches, and last the
newest download or build. While something can be cancelled the footer says so.
The arrows, PgUp, PgDn, space, g and G scroll. q quits, except on the bookmarks
and history pages, where it goes back when there is a page to go back to.
Ctrl+C always quits.

o asks for an address to open, at the bottom of the screen: type it and press
Enter (Esc cancels). An address starts with http:// or https://; a bare host
name such as example.org/a.md gets https://. A file name is refused: typed
addresses are for the web, and local files are opened only from the command
line, by File, Open Local File, and through B and H. The page joins the session
history, so b comes back.

A link to an HTML page that has no Markdown copy is shown in reader view: its
text, links and pictures that have alt text, without scripts, styles or menus.

Text pasted into a prompt, an address or a search, is added to it without
control characters; Enter still runs it. Line breaks are removed from an
address and become spaces in a search. A paste anywhere else is ignored.

The dump verb prints the rendered page and its numbered links and exits, for a
script; -style NAME (dark, light, notty, ascii) and -width N shape it. See
cmarkbrowser-debug(7).

# SEE ALSO

cmarkbrowser(1), cmarkbrowser-neighbours(7), cmarkbrowser-search(7),
cmarkbrowser-files(7)
