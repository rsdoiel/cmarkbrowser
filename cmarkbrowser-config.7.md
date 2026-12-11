%cmarkbrowser-config(7) user manual | version 0.0.9 ed81509
% R. S. Doiel
% 2026-12-11

# NAME

cmarkbrowser-config — the configuration file

# DESCRIPTION

cmarkbrowser keeps everything of yours in one directory: the configuration file
cmarkbrowser.yaml, the bookmarks, the history and the memory of the last sync.
It is the first of these that applies:

1. the directory the CMARKBROWSER_DIR variable names (made when first needed)
2. .cmarkbrowser in the working directory (that one only, never a parent's; you
   make it, with init or mkdir)
3. cmarkbrowser in your data directory: ~/.local/share/cmarkbrowser
   ($XDG_DATA_HOME is used when set), on macOS
   ~/Library/Application Support/cmarkbrowser, on Windows
   %LocalAppData%\cmarkbrowser

The first two make a workspace, with bookmarks and history of its own.
Nothing is layered, so a workspace reads only its own configuration file. A .cmarkbrowser that comes with something you cloned
decides where your bookmarks and history are written when you start there.

cmarkbrowser init DIR makes DIR a workspace: it writes DIR/.cmarkbrowser/
cmarkbrowser.yaml with every setting commented out. cmarkbrowser init alone
writes the file in the directory chosen above. Missing folders are made and a
file that is there is never changed. Since a parent's .cmarkbrowser is not
looked for, name it in CMARKBROWSER_DIR to use a workspace from its subfolders. init
makes nothing of cmarkfind's; for index sets of its own, run cmarkfind init in
a .cmarkfind there. A folder named init is opened as ./init. Exit 0, also when
the file is there; 2 for bad arguments; 73 or 77 when it cannot be written.

By default the configuration file is
~/.local/share/cmarkbrowser/cmarkbrowser.yaml. It is read before anything is
fetched. A missing file is fine; a file that
is there and wrong is an error (exit 78). A relative path in it starts at the
directory that holds it; ~ and variables are not expanded.

Settings so far:

user-agent
: The User-Agent sent with every request, so a site can tell who is asking. The
  default is cmarkbrowser/VERSION. Example:

      user-agent: cmarkbrowser/0.0.4 (+https://example.org/about)

db
: off turns the index off. It takes no other value: cmarkfind.yaml names the
  index file (see cmarkbrowser-db(7)).

bookmarks
: The Markdown file m adds to and B opens. The default is bookmarks.md in
  cmarkbrowser's directory.

bonbon-bookmarks
: BonBon's bookmarks file, for sync-bookmarks. The default is
  BonBon/bookmarks.opml under the system's configuration directory
  (~/.config/BonBon on Linux). A workspace has no default. Example:

      bonbon-bookmarks: /home/me/BonBon-data/bookmarks.opml

history
: The Markdown file visited pages are recorded in, and the start page when no
  URL is given, or off for none, which starts on the welcome page. The default
  is history.md in cmarkbrowser's directory.

style
: The glamour style: dark (default), light, notty or ascii. dump -style
  overrides it.

width
: The columns dump wraps to (default 80). dump -width overrides it.

The old corpus key is now db; a file that still has corpus is an error.

# SEE ALSO

cmarkbrowser(1), cmarkbrowser-db(7), cmarkbrowser-exit-status(7)
