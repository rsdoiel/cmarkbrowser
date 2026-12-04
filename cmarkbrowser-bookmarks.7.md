%cmarkbrowser-bookmarks(7) user manual | version 0.0.6 33cc34a
% R. S. Doiel
% 2026-12-01

# NAME

cmarkbrowser-bookmarks — bookmarks and history

# DESCRIPTION

m adds the page being shown to a bookmarks file and B opens it. The file is
ordinary Markdown: the file named by the bookmarks key of the configuration
file, else bookmarks.md in the working directory when there is one, else
bookmarks.md in the configuration directory (~/.config/cmarkbrowser on Linux,
see cmarkbrowser-config(7); it is made when first needed, readable only by
you). It is a list with a link and the date for each page, created with a
"# Bookmarks" heading when it is missing and never rewritten, only added to. A
page already in it is not added twice. Open it with B, or give it as the
argument, and follow its links like any page; b comes back to it. Edit it by
hand if you like.

Every page shown is recorded in a history file: the file named by the history
key of the configuration file, else history.md in the working directory when
there is one, else history.md in the configuration directory. It is newest
first: a list with a link and the date and time, and an address visited again
moves to the top. The list keeps the 500 latest. H opens it as a page, and with no URL on the command line
cmarkbrowser starts from it, so you can click to where you left off. The file is
rewritten by cmarkbrowser; keep notes elsewhere.

history: off in the configuration file records nothing; dump never records. The
session history (b and f) is kept in memory either way.
Local pages are never recorded and cannot be bookmarked.

# SEE ALSO

cmarkbrowser(1), cmarkbrowser-reading(7), cmarkbrowser-local(7)
