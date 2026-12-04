%cmarkbrowser-config(7) user manual | version 0.0.6 33cc34a
% R. S. Doiel
% 2026-12-01

# NAME

cmarkbrowser-config — the configuration file

# DESCRIPTION

If ~/.config/cmarkbrowser/cmarkbrowser.yaml exists ($XDG_CONFIG_HOME is used when
set; on macOS the folder is ~/Library/Application Support/cmarkbrowser, on
Windows %AppData%\cmarkbrowser) it is read before anything is fetched. A missing
file is fine; a file that is there and wrong is an error (exit 78).

Settings so far:

user-agent
: The User-Agent sent with every request, so a site can tell who is asking. The
  default is cmarkbrowser/VERSION. Example:

      user-agent: cmarkbrowser/0.0.4 (+https://example.org/about)

db
: The cmarkfind index file for S, F and find, or off for none. -db FILE
  overrides it, and CMARKFIND_DB is used when it is not set. Example:

      db: ~/.local/share/cmarkfind/corpus.db

bookmarks
: The Markdown file m adds to and B opens. The default is bookmarks.md in the
  working directory when there is one, else in the configuration directory.

bonbon-bookmarks
: BonBon's bookmarks file, for sync-bookmarks. The default is
  BonBon/bookmarks.opml under the system's configuration directory
  (~/.config/BonBon on Linux). Example:

      bonbon-bookmarks: /home/me/BonBon-data/bookmarks.opml

history
: The Markdown file visited pages are recorded in, and the start page when no
  URL is given, or off for none. The default is history.md in the working
  directory when there is one, else in the configuration directory.

style
: The glamour style: dark (default), light, notty or ascii. dump -style
  overrides it.

width
: The columns dump wraps to (default 80). dump -width overrides it.

The old corpus key is now db; a file that still has corpus is an error.

# SEE ALSO

cmarkbrowser(1), cmarkbrowser-db(7), cmarkbrowser-exit-status(7)
