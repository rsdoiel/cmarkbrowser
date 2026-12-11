package cli

/** HelpText is the cmarkbrowser(1) page shown by `cmarkbrowser -help`. The
 * placeholders {app_name}, {version}, {release_hash} and {release_date} are
 * filled by cmarkbrowser.FmtHelp.
 *
 * Example:
 *   fmt.Print(cmarkbrowser.FmtHelp(cli.HelpText, "cmarkbrowser", cmarkbrowser.Version, cmarkbrowser.ReleaseDate, cmarkbrowser.ReleaseHash))
 */
const HelpText = `%{app_name}(1) user manual | version {version} {release_hash}
% R. S. Doiel
% {release_date}

# NAME

{app_name} — a terminal browser for the Markdown web

# SYNOPSIS

{app_name} [open] [URL|PATH]

{app_name} dump [-style NAME] [-width N] URL|PATH

{app_name} find QUERY

{app_name} sync-bookmarks

{app_name} import-bookmarks FILE

{app_name} export-bookmarks [-opml] [FILE]

{app_name} init [DIR]

{app_name} help [TOPIC]

{app_name} version

{app_name} license

The option -debug FILE goes before the verb or after it.

# DESCRIPTION

{app_name} fetches a page as Markdown, shows it in the terminal and follows
its links. It is modelled on Dave Winer's BonBon: HTML in a page is stripped,
a page cannot carry its own styling, and a site's table of contents is read
from /.well-known/toc.opml.

Press : (or Alt with F, E, V, H, B, S or P) for the menus and ? for the keys; see
{app_name}-menus(7). In the browser, Tab and Shift-Tab move between links (the focused link's
address is shown at the bottom) and Enter follows it. Or type a link's number
and press Enter. b and f go back and forward; ] and [ open the next and
previous page that the page names in its urlNext and urlPrev front matter, or,
when it names none, that the site's table of contents gives (the nearest
.well-known/toc.opml above the page, with the outlines it includes; read the
first time one of these keys needs it, and remembered). As in BonBon the
outline is one list: ] is the line below the page, [ the line above, the ends
wrap, and a site the outline includes is a list of its own; Esc
undoes one thing: a typed number, a page or search on its way,
the focus, the search matches, then a download or build; arrows, PgUp, PgDn, space,
g and G scroll; q quits, except on the bookmarks and history pages, where it
goes back when there is a page to go back to.

/ searches the page. Type a Go regular expression (the RE2 syntax of the
regexp package) and press Enter: the page scrolls to the first match at or
below the top of the window, every match is marked and the current one is
highlighted. n goes to the next match and N to the previous one, wrapping at
either end. A pattern with no upper-case letter ignores case; an upper-case
letter makes it case sensitive; write (?i) or (?-i) to decide yourself. Text
is searched as you read it: the lines of one paragraph count as one run of
words, so a phrase is found even where the screen wrapped it, and a match never
runs from one paragraph into the next. / then Enter on an empty prompt repeats
the last search. A search belongs to the page it was run on.

m adds the page being shown to a bookmarks file and B opens it. The file is
ordinary Markdown: bookmarks.md in {app_name}'s directory (see
CONFIGURATION), or the file the bookmarks key of the configuration file names.
It
is a list with a link and the date for each page, created with a
"# Bookmarks" heading when it is missing; m only adds to it, and a page already
in it is not added twice. The sync-bookmarks verb, or Sync with BonBon in
the Bookmarks menu, keeps it and BonBon's bookmarks the same; that menu's Build
Bookmarks Index Set makes the pages it links to searchable. Open it with B, or give it as the
argument, and follow its links like any page; b comes back to it. Edit it by
hand if you like. Bookmarks move to and from other programs as Markdown or
OPML, with the import-bookmarks and export-bookmarks verbs or the File menu.

S replaces the footer with a search prompt; Tab cycles the targets Page, Search
Index Set, Search All Index Sets and Service, Enter runs the query and Esc
abandons it. Only Service sends the words you type to another program. Your
index sets are the indexes cmarkfind keeps on your machine, recorded in one
SQLite file, the index file (built, downloaded or referenced); F builds the index
set of the site being read from every page of its table of contents (a
local site whole) each time, and nothing is added unless F is pressed. The Search menu's
Indexer submenu (Alt+S) downloads, references, refreshes, replaces and deletes a
site's published index set, each after a question that says what it costs. The
cmarkfind program's configuration file, cmarkfind.yaml, names the index file
(see {app_name}-db(7)); db: off in {app_name}'s configuration file turns the
index off.

o asks for an address to open, at the bottom of the screen: type it and press
Enter (Esc cancels). An address starts with http:// or https://; a bare host
name such as example.org/a.md gets https://. A file name is refused: typed
addresses are for the web, and local files are opened only from the command
line, by File, Open Local File, and through B and H. The page joins the session
history, so b comes back.

Every page shown is recorded in a history file: history.md in {app_name}'s
directory, or the file the history key of the configuration file names. It is newest
first: a list with a link and the date and time, and an address visited again
moves to the top. The list keeps the 500 latest. H opens it as a page, and with no URL on the command
line {app_name} starts from it, so you can click to where you left off; with no
history yet, or history: off, it starts on a welcome page. The file
is rewritten by {app_name}; keep notes elsewhere. history: off records nothing;
dump never records. The session history (b and f) is kept in memory either way.

Given a path instead of an address, {app_name} browses a site on your own file
system, with no web server and no protocol: {app_name} ./ browses the current
folder, starting at its index.md; a Markdown file starts at that file. The
site root is the folder you gave (for a file, the nearest folder above it with
a .well-known/toc.opml, else its own folder). A link in a page is a path:
b.md is next to the page, ../c.md is above it, and /d.md is relative to the site
root, as on the web; a link to x.html opens x.md when there is one. Links to
http:// and https:// addresses go to the web as usual. A link that would leave
the site root, by .. or through a symlink, is refused, and so is any file:
address, in any page: nothing a page says can read a file outside the folder
you named. ] and [ use the site's .well-known/toc.opml read from the folder
(its addresses match by path, so a site not yet published works). The point is
to preview a site and edit it: local pages are never recorded in the history
file and cannot be bookmarked. A directory with no index.md is exit 66; a
file: address on the command line is a usage error.

e edits the page being shown in your text editor ($VISUAL, else $EDITOR; a
value such as "code -w" works; neither set is a message, not a guess). The
browser steps aside while the editor runs and shows the page again, at the same
place, when it exits. A local file (a page of a local site, the history file)
is edited in place. The bookmarks file is edited as a copy, and you are asked
before it replaces the file. A remote page cannot be saved back, so
its source, front matter included, is saved as a new file in your Downloads
folder (never replacing one, a.md then a-1.md) and that copy is edited; keep it
or delete it. A reader view has no Markdown source and is refused.

Local files are otherwise opened only through File, Open Local File, and B and H, never from a
link.

A link to something that is not a page is shown the way BonBon shows it. XML
(RSS, Atom, OPML, any XML) and text (plain text, JSON, YAML, CSV, code) are
shown as source, in a block, up to 1 MB, with control characters removed so
nothing in a file can steer your terminal. An image or any other file (a PDF,
an archive) is noted with its type, size and address and is not downloaded; a
terminal cannot show a picture. These are ordinary pages: they go in the
history, can be bookmarked and, if they are source, e edits a copy of them.
In a local site the same rules go by the file's extension.

A link to an HTML page that has no Markdown copy is shown in reader view: its
text, links and pictures that have alt text, without scripts, styles or menus.

# OPTIONS

-h, -help, help [TOPIC]
: Show this help, or one topic's page. -help index (or help index) lists the topics. Each is
  also a manual page of section 7, {app_name}-TOPIC(7).

-l, -license, license
: Show the license.

-v, -version, version
: Show the version.

open [URL|PATH]
: Browse. The default when no verb is given. With no URL the browser starts
  from the history file, or on a welcome page when there is no history.

dump [-style NAME] [-width N] URL|PATH
: Fetch the URL, print the rendered page and its numbered links, and exit.
  -style is a glamour style: dark (default), light, notty, ascii. -width is
  the columns to wrap to (default 80). Both default to the style and width
  keys of the configuration file.

find QUERY
: Search the index and print the results page's Markdown on standard output,
  with no browser. Exit 0 with matches, 1 with none, 66 when there is no
  index, 65 when the file is not an index or has a newer schema.

sync-bookmarks
: Synchronize the bookmarks file with BonBon's. A preview lists every change to
  each file and one question applies them all; the default is no. Quit BonBon
  first when its file needs a change. With no terminal the preview is printed
  and nothing is written. See {app_name}-bookmarks(7).

import-bookmarks FILE
: Add the bookmarks of FILE, a .md, .markdown or .opml file, to the bookmarks
  file, and say how many were added and skipped. Nothing already there is
  changed or removed. See {app_name}-bookmarks(7).

export-bookmarks [-opml] [FILE]
: Write the bookmarks to FILE, as Markdown or OPML by its extension. An
  existing file is not replaced. With no FILE the Markdown is printed, or OPML
  with -opml.

init [DIR]
: Write a starting {app_name}.yaml, every setting commented out, and print its
  path. With DIR it goes in DIR/.{app_name}, making a workspace of DIR;
  without, in the directory CONFIGURATION chooses. Missing folders are made and
  a file that is there is never changed. See {app_name}-config(7).

-debug FILE
: Append a log of the session to FILE, one JSON object per line: every key
  pressed, every address tried (the same address, the page's declared Markdown
  alternate, the .md sibling) with its status, size, time and outcome, which of
  them produced the page, the time each step took, and the exit code. It holds
  addresses, key names, counts and times, never page content. The file is
  created with mode 0600. Use it to see why a page opened as it did, and to
  send a session to someone who can read it.

# CONFIGURATION

{app_name} keeps everything of yours in one directory: the configuration file
{app_name}.yaml, the bookmarks, the history and the memory of the last sync. It
is the first of these that applies:

1. the directory the CMARKBROWSER_DIR variable names (made when first needed)
2. .{app_name} in the working directory (that one only, never a parent's; you
   make it, with init or mkdir)
3. {app_name} in your data directory: ~/.local/share/{app_name}
   ($XDG_DATA_HOME is used when set), on macOS
   ~/Library/Application Support/{app_name}, on Windows %LocalAppData%\{app_name}

The first two make a workspace, with bookmarks and history of its own:
{app_name} init DIR makes one. Nothing is layered, so a workspace reads
only its own configuration file.

By default the configuration file is
~/.local/share/{app_name}/{app_name}.yaml. It is read before anything is
fetched. A missing file is fine; a file that is there and wrong is an error (exit 78). A relative path in it starts at
the directory that holds it; ~ and variables are not expanded. Settings so far:

user-agent
: The User-Agent sent with every request, so a site can tell who is asking.
  The default is cmarkbrowser/VERSION. Example:

      user-agent: cmarkbrowser/0.0.2 (+https://example.org/about)

db
: off turns the index off, so S's index set targets, F, find and the Indexer
  submenu do nothing. It takes no other value: cmarkfind.yaml names the index
  file.

bookmarks
: The Markdown file m adds to and B opens. The default is bookmarks.md in
  {app_name}'s directory.

bonbon-bookmarks
: BonBon's bookmarks file, for sync-bookmarks. The default is
  BonBon/bookmarks.opml under the system's configuration directory
  (~/.config/BonBon on Linux). A workspace has no default: it is synchronized
  only when this is set.

history
: The Markdown file visited pages are recorded in, newest first, and the
  start page when no URL is given; H opens it. off records nothing, and the
  welcome page is the start. The
  default is history.md in {app_name}'s directory.

style
: The glamour style: dark (default), light, notty or ascii.

width
: The columns dump wraps to (default 80).

The old corpus key is now db; a file that still has corpus is an error.

# EXIT STATUS

0
: Success.

1
: find matched nothing.

2
: Bad command line.

65
: sync-bookmarks cannot read a file, or cannot change it without losing
  something; import-bookmarks cannot read the file given. Or: the page is not Markdown (and not HTML), its front matter is not valid, or
  the file named is not text; or the index file is not an index file or is newer than
  this program reads.

66
: A file sync-bookmarks needs is not there; the file import-bookmarks names is
  not there, or export-bookmarks has no bookmarks file to read. Or: the page is not there (404 or 410), the path named does not exist, the
  directory named has no index.md, or find has no index to read. A directory
  chosen for cmarkfind, by CMARKFIND_DIR or .cmarkfind, has no cmarkfind.yaml.

69
: The server cannot be reached.

70
: A bug.

73
: The -debug file cannot be created, or export-bookmarks cannot write its file
  (one that is there already included).

74
: sync-bookmarks or import-bookmarks could not write.

75
: The index file is locked by another program; try again. For sync-bookmarks:
  BonBon is running and its file needs a change, or a file changed after the
  preview.

77
: The operating system refused access to the path named.

78
: A configuration file, {app_name}.yaml or cmarkfind.yaml, is there and wrong.
  For sync-bookmarks: a workspace has no bonbon-bookmarks key.

# SEE ALSO

{app_name}-reading(7), {app_name}-menus(7), {app_name}-neighbours(7), {app_name}-search(7),
{app_name}-db(7), {app_name}-bookmarks(7), {app_name}-local(7),
{app_name}-editing(7), {app_name}-files(7), {app_name}-debug(7),
{app_name}-config(7), {app_name}-exit-status(7)

cmarkfind(1), BonBon (Dave Winer)
`
