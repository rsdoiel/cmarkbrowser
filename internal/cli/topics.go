package cli

import (
	"fmt"
	"io"

	cmarkbrowser "github.com/rsdoiel/cmarkbrowser"
)

/** Topic is one subject of `cmarkbrowser -help`: a manual page of section 7,
 * cmarkbrowser-NAME(7).
 *
 * Fields:
 *   Name (string)    — the topic and the last part of the page's name
 *   Summary (string) — one line, shown by `-help index` and as the page's NAME
 *   Body (string)    — the page after NAME, in Markdown, with # headings
 *
 * Example:
 *   for _, t := range cli.Topics { fmt.Println(t.Name, t.Summary) }
 */
type Topic struct {
	Name, Summary, Body string
}

/** Topics lists the help topics in the order `-help index` shows them. The
 * Makefile's TOPICS line names the same set (a test checks it).
 *
 * Example:
 *   n := len(cli.Topics)
 */
var Topics = []Topic{
	{"reading", "moving around a page and following links", `# DESCRIPTION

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
`},
	{"menus", "the menu bar and its keys", `# DESCRIPTION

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
`},
	{"neighbours", "the next and previous page", `# DESCRIPTION

] opens the next page and [ the previous one. A page can name them in its own
front matter, as urlNext and urlPrev. When it names none, cmarkbrowser asks the
site's table of contents: the nearest .well-known/toc.opml above the page, with
the outlines it includes. It is read the first time one of these keys needs it,
and remembered.

As in BonBon the outline is one list. ] is the line below the page and [ the
line above, groups do not stop the arrows, the ends wrap, and a site the outline
includes is a list of its own.

A neighbour with nothing at its address (a non-2xx answer, or none) is passed
over, as BonBon does. Each address is asked about once and the answer is
remembered; at most 12 candidates are tried per key press. This is for web
pages; a local site already skips a file that is not there.

A site with no table of contents says so in the status line.

# SEE ALSO

cmarkbrowser(1), cmarkbrowser-local(7), cmarkbrowser-reading(7)
`},
	{"search", "search the page, an index set, all your index sets or a service", `# DESCRIPTION

S replaces the footer with a search prompt that names where the query will go.
Tab moves to the next target and Shift+Tab to the previous one, Enter runs the
query on the active target and Esc abandons it. A target that is not available
is skipped. The targets are:

Page
: Finds text in the page being read, which is also what / does. The query stays
  here. Type a Go regular expression (the RE2 syntax of the regexp package): the
  page scrolls to the first match at or below the top of the window, every match
  is marked and the current one is highlighted. n goes to the next match and N to
  the previous one, wrapping at either end. A pattern with no upper-case letter
  ignores case; an upper-case letter makes it case sensitive; write (?i) or
  (?-i) to decide yourself. The lines of one paragraph count as one run of words,
  so a phrase is found even where the screen wrapped it. / then Enter on an empty
  prompt repeats the last search.

Search Index Set
: Searches the index the site you are reading publishes for cmarkfind, here on
  your machine. The query words are not sent. If you hold a copy of that index (a
  downloaded index set, see cmarkbrowser-db(7)) nothing is sent to the site at
  all. Otherwise the index files the search needs are fetched, and which files
  are fetched depends on the words, so the site can infer something about them.
  Downloading the index set keeps it off the wire.

Search All Index Sets
: Searches every index set you hold together, built, downloaded and referenced,
  and the index the site publishes if it has one and you do not already hold it.
  A referenced index set is fetched as Search Index Set does. A search service is
  never part of it.

Service
: Searches the service the page offers (a Link header with rel="search", the
  search entry of /.well-known/cmarkfind.json, or the urlSearch entry of
  /.well-known/bonbon.json). This is the only target that sends the words you
  typed to another program. A service on another origin than the page's is asked
  about first, with a y/n question, and nothing is sent before y; a yes holds for
  that origin until you quit.

The prompt opens on the target you used last. The first time it opens on Search
Index Set if the site publishes an index, else Search All Index Sets, else Page,
and never on Service. Page results are marks in the page. Search Index Set and
Search All Index Sets results are a page made here, like find's (b runs the
query again; it is not kept in the history). Service
results are the service's own page and are in the history.

What a site offers is learned once per site and run, when you first press S or
open the Search menu, and never when a page loads; the prompt says (checking...)
until it knows.

The Search menu (Alt+S, or : then S) holds these searches and the Indexer
submenu. Rows that do not apply are greyed, with the reason beside them.

# SEE ALSO

cmarkbrowser(1), cmarkbrowser-db(7), cmarkbrowser-reading(7)
`},
	{"db", "your index sets and the index file: build, download, refresh", `# SYNOPSIS

cmarkbrowser find QUERY

# DESCRIPTION

Your index sets are the indexes cmarkfind keeps on your machine, recorded in one
SQLite file, the index file, and searched offline. There are three kinds. A built
index set is made by fetching a site's pages and indexing them here (F). A
downloaded one is a copy of an index a site publishes, kept whole; searching it
sends the site nothing. A referenced one keeps only the manifest of a published
index, and each search fetches index files from the site, which can show what you
search for. The Search menu's Indexer submenu shows the Index Sets page, one row
per index set with its kind, generation, pages and when it was last checked.

S then Tab to Search All Index Sets searches them together (see
cmarkbrowser-search(7)). Results are a page like any other, with numbered links,
the matching text and a count of the pages searched; b comes back to it and runs
the query again. The query is words, "phrases", AND, OR, NOT and word*; anything
else is searched as plain words.

When the index set a result comes from has facets (the cmarkfind program defines
them with indexer fields), the results page lists them first, under Facets: each
facet's label, and under it its values with how many of the result's pages have
each, such as go (23). The hits follow under Results, numbered as before. A
facet's value is a link, and the links take the first numbers. Following one runs
the same query narrowed to that value, a results page with facets of its own, so
you can narrow again; b comes back to the page you left and runs its query
again. An index set with no facets shows only the hits. find prints the same
page.

F builds the index set of the site being read from every page of the table of
contents that lists the page (a local site is built whole). It reads the whole
site each time, so a big site takes a while; the index set already there is kept
if the build fails. Nothing is added unless F is pressed. To keep a site up to
date from the command line, use the cmarkfind program.

The Indexer submenu keeps your index sets up to date. Download Index Set… asks
first, with the size: download about N files, at least X, from HOST? (the count is
exact and the size a lower bound, since the page text files' sizes are not
listed). y downloads it; n or Esc fetches nothing. Reference Index Set… asks too,
and says that each search will fetch files. Delete Index Set… deletes a
downloaded or referenced index set after asking; it will not delete one you
built. Replace Index Set… makes the site's downloaded or referenced index set
again from the manifest it recorded; the copy you hold stays until the new one is
whole, and files it already has are not fetched again.

A published index is read from a site no faster than one file a second, longer
if the site's robots.txt asks for a Crawl-delay, so a first search of a site's
index or a download can take minutes. A site that answers 429 or 503 ends that
search or change; the next one asks again. A download that does not finish keeps
the files that arrived whole, and the next one fetches the rest.

The status line counts the files and bytes of a download, and the pages of a
build from the web; a search and a build of a local site show no count. Esc
cancels a download or a build (see cmarkbrowser-reading(7) for what it undoes
first). A cancelled download keeps the files it fetched, and the index sets you
hold are unchanged.

Refresh Index Set checks the manifest first. An equal generation says it is
current and fetches no file; a newer one asks the download question; an older
one is refused as a rollback. A referenced index set only has its manifest
replaced. Refresh All Index Sets checks every downloaded and referenced index
set, asks once for all the newer ones, refreshes each, and ends with counts
(refreshed 2, current 1, failed 1) and the first failure's reason. Built index
sets are left alone; the cmarkfind program refreshes those. A failed download or
refresh leaves your index sets as they were.

These write to the index file you share with the cmarkfind program and with
cmarkfind server. If another program has it locked the status line says the index
sets are busy; try again, and nothing is half done.

find QUERY does the search with no browser: it prints the results page's
Markdown on standard output. Exit 0 with matches, 1 with none, 66 when there is
no index, 65 when the file is not an index or has a newer schema.

cmarkfind.yaml names the index file (index_file) and its indexes' directory
(index_dir). It is the one the cmarkfind program reads, from the directory in
CMARKFIND_DIR, else .cmarkfind in the working directory, else cmarkfind in your
data directory; with no file there the index file is index.db in that last
directory. A directory chosen by CMARKFIND_DIR or .cmarkfind that has no
cmarkfind.yaml is exit 66, and a file that is wrong is exit 78. db: off in
cmarkbrowser's configuration file turns the index off, and cmarkfind.yaml is
then not read: S's two index set targets, F and the Indexer submenu are
greyed.

Text in an index comes from sites you do not control. A result shows it as text
only: it can make no link, image or terminal hyperlink of its own.

# SEE ALSO

cmarkbrowser(1), cmarkbrowser-search(7), cmarkbrowser-config(7), cmarkfind(1), cmarkfind-query(7)
`},
	{"bookmarks", "bookmarks and history", `# DESCRIPTION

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
`},
	{"local", "browse a site on your own file system", `# DESCRIPTION

Given a path instead of an address, cmarkbrowser browses a site on your own file
system, with no web server and no protocol: cmarkbrowser ./ browses the current
folder, starting at its index.md; a Markdown file starts at that file.

The site root is the folder you gave (for a file, the nearest folder above it
with a .well-known/toc.opml, else its own folder). A link in a page is a path:
b.md is next to the page, ../c.md is above it, and /d.md is relative to the site
root, as on the web; a link to x.html opens x.md when there is one. Links to
http:// and https:// addresses go to the web as usual.

A link that would leave the site root, by .. or through a symlink, is refused,
and so is any file: address, in any page: nothing a page says can read a file
outside the folder you named. ] and [ use the site's .well-known/toc.opml read
from the folder (its addresses match by path, so a site not yet published works).

The point is to preview a site and edit it: local pages are never recorded in
the history file and cannot be bookmarked. A directory with no index.md is exit
66; a file: address on the command line is a usage error. Local files are
otherwise opened only through File, Open Local File, and B and H, never from a
link.

# SEE ALSO

cmarkbrowser(1), cmarkbrowser-editing(7), cmarkbrowser-neighbours(7)
`},
	{"editing", "edit the page you are reading", `# DESCRIPTION

e edits the page being shown in your text editor ($VISUAL, else $EDITOR; a value
such as "code -w" works; neither set is a message, not a guess). The browser
steps aside while the editor runs and shows the page again, at the same place,
when it exits.

A local file (a page of a local site, the history file) is edited in place. The
bookmarks file is edited as a copy that you confirm; see
cmarkbrowser-bookmarks(7). A remote page cannot be saved back, so its source, front matter
included, is saved as a new file in your Downloads folder (never replacing one,
a.md then a-1.md) and that copy is edited; keep it or delete it. A reader view
has no Markdown source and is refused.

# SEE ALSO

cmarkbrowser(1), cmarkbrowser-local(7), cmarkbrowser-files(7)
`},
	{"files", "links that are not pages", `# DESCRIPTION

A link to something that is not a page is shown the way BonBon shows it.

XML (RSS, Atom, OPML, any XML) and text (plain text, JSON, YAML, CSV, code) are
shown as source, in a block, up to 1 MB, with control characters removed so
nothing in a file can steer your terminal.

An image or any other file (a PDF, an archive) is noted with its type, size and
address and is not downloaded; a terminal cannot show a picture.

These are ordinary pages: they go in the history, can be bookmarked and, if they
are source, e edits a copy of them. In a local site the same rules go by the
file's extension.

A link to an HTML page that has no Markdown copy is shown in reader view: its
text, links and pictures that have alt text, without scripts, styles or menus.

# SEE ALSO

cmarkbrowser(1), cmarkbrowser-reading(7), cmarkbrowser-editing(7)
`},
	{"debug", "-debug, dump and what they show", `# DESCRIPTION

-debug FILE appends a log of the session to FILE, one JSON object per line:
every key pressed, every address tried (the same address, the page's declared
Markdown alternate, the .md sibling) with its status, size, time and outcome,
which of them produced the page, the time each step took, and the exit code. It
holds addresses, key names, counts and times, never page content. The file is
created with mode 0600 (exit 73 when it cannot be created). Use it to see why a
page opened as it did, and to send a session to someone who can read it.

The dump verb fetches the URL, prints the rendered page and its numbered links, and
exits. -style NAME picks the glamour style (dark, the default, light, notty or
ascii) and -width N the columns (default 80); the style and width keys of the
configuration file set the defaults. dump never records history.

# EXAMPLES

    cmarkbrowser dump -style notty https://rsdoiel.github.io/blog/index.md | less
    cmarkbrowser -debug session.jsonl https://example.org/

# SEE ALSO

cmarkbrowser(1), cmarkbrowser-exit-status(7)
`},
	{"config", "the configuration file", `# DESCRIPTION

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
`},
	{"exit-status", "what the exit codes mean", `# DESCRIPTION

cmarkbrowser uses the exit codes of the workspace convention.

# EXIT STATUS

0
: Success.

1
: find matched nothing.

2
: Bad command line.

65
: sync-bookmarks cannot read a file, or cannot change it without losing
  something; import-bookmarks cannot read the file given. Or: the page is not Markdown (and not HTML), its front matter is not valid, or the
  file named is not text; or the index file is not an index file or is newer than this
  program reads.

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
: A configuration file, cmarkbrowser.yaml or cmarkfind.yaml, is there and
  wrong. For sync-bookmarks: a workspace has no bonbon-bookmarks key.

# SEE ALSO

cmarkbrowser(1), cmarkbrowser-config(7)
`},
}

// topicPage is the section 7 page for t, with its placeholders filled.
func topicPage(t Topic) string {
	src := fmt.Sprintf("%%{app_name}-%s(7) user manual | version {version} {release_hash}\n%% R. S. Doiel\n%% {release_date}\n\n# NAME\n\n{app_name}-%s — %s\n\n%s",
		t.Name, t.Name, t.Summary, t.Body)
	return cmarkbrowser.FmtHelp(src, appName, cmarkbrowser.Version, cmarkbrowser.ReleaseDate, cmarkbrowser.ReleaseHash)
}

// helpTopic writes the page for name, or the index for "index". An unknown
// topic is a usage error that names the index.
func helpTopic(w io.Writer, name string) error {
	if name == "index" {
		width := 0
		for _, t := range Topics {
			width = max(width, len(t.Name))
		}
		for _, t := range Topics {
			fmt.Fprintf(w, "%-*s  %s\n", width, t.Name, t.Summary)
		}
		return nil
	}
	for _, t := range Topics {
		if t.Name == name {
			fmt.Fprint(w, topicPage(t))
			return nil
		}
	}
	return fmt.Errorf("%w: no help for %q (cmarkbrowser -help index lists the topics)", ErrUsage, name)
}
