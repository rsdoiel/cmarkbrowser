# cmarkbrowser User Manual

cmarkbrowser reads the Markdown web in a terminal. This page is how to use it;
the [Command Reference](command_reference.md) lists every key and option. Run it
with an address or a path:

~~~shell
cmarkbrowser https://rsdoiel.github.io/blog/index.md
cmarkbrowser ./
~~~

## Reading

Arrow keys, PgUp, PgDn, space, `g` and `G` scroll. `q` quits.

Links are numbered, like `[3]`. Press Tab to move to the next link, Shift-Tab to
the previous one, and Enter to follow the focused link. Or type a link's number
and press Enter. `b` goes back and `f` goes forward, each to the place on the page where you left it. Esc undoes one thing: a typed
number, then a page or search on its way, then the focus, then the search
matches, and last the newest download or build.

A page is Markdown with optional front matter. HTML inside a page is removed, as
a BonBon browser does, and a page cannot change how it looks.

Front matter is a YAML block at the very top of the file: a first line of `---`,
then the block, closed by a line of `---` or `...`. If the block is never closed
the whole file is shown as it is and the status line says the front matter is not
closed (`dump` says so on standard error). A block that is not valid YAML, or is
not a list of keys and values, makes the page an error (exit 65).

In the text of a page, `{{page.NAME}}` is replaced by the front matter value NAME
(spaces inside the braces are allowed, and `{{page.source.title}}` reaches into a
table), except in code. A name the page does not have stays as written and is
reported. When the page has a `link` value, the expanded `title` is a link to it.
Includes (`@include-text-block`) are not expanded: they are a step the server or
the build does before it publishes a page, so a page that still holds one shows
it as text.

## Opening an address

Press `o`, type an address and press Enter. An address starts with `http://` or
`https://`; a bare host such as `example.org/a.md` gets `https://`. A file name
is not accepted here (see Local sites). `Esc` cancels. Text can be pasted into
this and the search prompts. Control characters are dropped; line breaks are
removed from an address and become spaces in a search.

## The next and previous page

`]` opens the next page and `[` the previous one. A page can name them in its own
front matter as `urlNext` and `urlPrev`. When it names none, cmarkbrowser asks the
site's table of contents, `/.well-known/toc.opml`: it reads the site root's file
first, then the folders between the root and the page, and follows the outlines
it includes from the same site. As in BonBon, the outline is read as one list,
top to bottom, a page with outlines under it before them: `]` is the line below
the page and `[` the line above. Groups do not stop the arrows and the ends
wrap, from the last line to the first. A site the outline includes is a list of
its own, so its last page wraps to its first. A neighbour with nothing at its address
(a non-2xx answer, or none) is passed over, as BonBon does: each address is asked
about once, the answer is remembered, and at most 12 candidates are tried per key
press. A site with no table of contents says so in the status line.

## Menus

The footer reads `menu ":"  help "?"  quit "q"`. `:` opens the menu bar (File,
Edit, View, History, Bookmarks, Search, Help), and `Alt` with `F`, `E`, `V`,
`H`, `B`, `S` or `P` opens one menu. Arrow keys or `Tab` move, `Enter` runs a
row, a row's mnemonic letter runs it at once and `Esc` closes the menu. Every row
that has a key shows it, and a row that does not apply is greyed with the
reason. `?` opens the keys; Help also has License and About.

**File, Open Local File** takes a typed path: `~` is your home directory, `Tab`
completes names, and a folder opens at its `index.md`. **File, Open Recent**
lists History and the ten web pages you visited last, run by `1` to `9` and `0`;
there is no such row without a history. **File, Save As** writes the page's
Markdown, front matter included, to a path you type, and asks before replacing a
file. A reader view has no Markdown, so it cannot be saved.

The **Bookmarks** menu lists your bookmarks, a nested list as a submenu. Press
`1` to `9` or `0` for the first ten rows of a list, or move with `Up` and `Down`
and press `Enter`. `Left` or `q` closes one level, and a long menu scrolls.

**View, Reload** fetches the page again and keeps your place; if that fails, the
page you have stays. **View, View Source** shows the page's Markdown, front matter
included, with control characters written as `^X`. `q`, `Esc` or View Source
again goes back to the page.

`q` closes a menu, a submenu or a view, and cancels the sync preview. In the File
menu it quits. On the bookmarks and history pages it goes back, and quits when
there is nowhere to go back to; anywhere else it quits. `Ctrl+C` always quits.

## Searching

Press `S`: the footer becomes a search prompt that names where your words will go.
`Tab` moves to the next target, `Shift+Tab` to the previous one, `Enter` runs the
query and `Esc` abandons it. The same choices are in the Search menu (`Alt+S`).

- **Page** finds text in the page. `/` opens the prompt on it. Type a regular
  expression; every match is marked and the page scrolls to the first one. `n` and
  `N` go to the next and previous match. A pattern with no capital letters ignores
  case. `/` then Enter repeats the last search.
- **Search Index Set** searches the index the site publishes for cmarkfind. Your
  words are not sent: the search runs here. With a downloaded copy (below) nothing
  at all is sent to the site; otherwise index files are fetched, and which ones
  depends on your words.
- **Search All Index Sets** searches every index set you hold, together, offline.
- **Service** searches the search service the page offers. This is the one target
  that sends what you typed to another program. A service on another site is asked
  about first, and nothing is sent until you answer `y`.

A target the page cannot use is skipped. What a site offers is looked up once per
site and run, when you first press `S` or open the Search menu, never when a page
loads. The query for the two index set targets is words, "phrases", `AND`, `OR`, `NOT` and
`word*`. Their results are a page like any other (numbered links, the matching
text, a count of the pages searched); `b` comes back to it and runs
the query again.

## Your index sets

Your index sets are the indexes cmarkfind keeps on your machine, recorded in one
SQLite file, the index file. There are three kinds: **built** (made here by `F`),
**downloaded** (a copy of an index a site publishes, searched with nothing sent)
and **referenced** (only the manifest is kept, and each search fetches files, which
can show what you search for). The Search menu's Indexer submenu has Index Sets,
which lists them.

- `F` builds the index set of the site you are reading from every page of the
  table of contents that lists the page (a local site is built whole). It reads
  the whole site each time, so a big site takes a while. Nothing is added unless
  you press `F`.
- **Indexer > Download Index Set** asks first: `download about N files, at
  least X, from HOST? (y/n)`. The count is exact; the size is a lower bound.
- **Indexer > Reference Index Set** keeps only the manifest, after saying that
  each search will fetch files from the site.
- **Indexer > Delete Index Set** deletes it, after asking. An index set you built
  is not deleted here; use `cmarkfind indexer delete`.
- **Indexer > Replace Index Set** deletes the site's downloaded or referenced
  index set and fetches it again from the manifest it recorded.
- **Refresh Index Set** and **Refresh All Index Sets** check for a newer
  generation. A current index is left alone, a newer one asks the download
  question (once, for all of them), and an older one is refused. A failed download
  or refresh leaves your index sets as they were.
- `cmarkbrowser find QUERY` prints the results page's Markdown on standard output,
  with no browser, for scripts. It exits 0 with matches, 1 with none, 66 when
  there is no index and 65 when the file is not an index file or is newer than
  this program reads.

While an index set is downloaded or built from the web, the status line counts
the files and bytes, or the pages. `Esc` cancels it: the index sets you hold are
unchanged, and a cancelled download keeps what it fetched, so the next one
resumes. A search and a build of a local site show no count.

These write the index file you share with the `cmarkfind` program and `cmarkfind
server`; if another program has it locked you are told to try again.
`cmarkfind.yaml`, the `cmarkfind` program's configuration file, names the index
file and the directory of its indexes. It is read from the directory in
`CMARKFIND_DIR`, else `.cmarkfind` in the folder you start in, else
`~/.local/share/cmarkfind`, where the index file is `index.db`. `db: off` in
cmarkbrowser's configuration file turns the index off. Build a big site, or keep one up to date,
with the `cmarkfind` program.

## History and bookmarks

Every web page you visit is added to `history.md`, newest first, and `H` opens
it as a page: click back to where you left off. Start cmarkbrowser with no
address and it opens the history, or, the first time, a welcome page that says
how to open the menus and has a few links to start from. `history: off` in the configuration file
records nothing, and `history: FILE` uses another file.

Press `m` to add the page you are reading to `bookmarks.md`, and `B` to open it.
The status line says why that bookmarks file is the one in use.

Both files are in cmarkbrowser's directory (see Configuration), unless the
`bookmarks` or `history` key names another. A `bookmarks.md` or `history.md` in
the folder you start in is no longer picked up by itself; a note says so when
there is one. Both are plain Markdown that you can read, edit and keep under
version control.

To keep your bookmarks and BonBon's the same, quit BonBon and run
`cmarkbrowser sync-bookmarks`. It lists every change to each file and asks once
before writing; both files are backed up. `cmarkbrowser help bookmarks` says
how the two are compared. In the browser, **Sync with BonBon** in the
Bookmarks menu does the same, and **Build Bookmarks Index Set** beside it makes the
text of your bookmarked pages searchable.

To change many bookmarks at once, choose **Edit Bookmarks** in the Bookmarks
menu, or press `e` on the bookmarks page. A copy opens in your editor; when you
leave it, you see what was added, retitled and removed and are asked whether to
take it. If you say no, your copy is kept and named. To change one, show your
bookmarks, press `Tab` until it is focused and choose **Edit This Bookmark**:
`Tab` moves between label and address, `Enter` saves, `Esc` cancels.

### Moving bookmarks to and from other programs

~~~shell
cmarkbrowser import-bookmarks feeds.opml    # add another list to yours
cmarkbrowser export-bookmarks bookmarks.opml
cmarkbrowser export-bookmarks -opml         # print it
~~~

**File, Import Bookmarks** and **File, Export Bookmarks** do the same and ask for
a path. The extension, `.md`, `.markdown` or `.opml`, gives the format. An
import only adds: folders are kept, an address you already have is skipped, and
so is one that is not `http` or `https`. A feed reader's OPML is read from its
`htmlUrl` where there is no `url`. An OPML file may be UTF-8, ISO-8859-1, US-ASCII or windows-1252. An export never
replaces a file without asking, and the command never does.

## Links that are not pages

- A link to an HTML page with a Markdown copy opens the copy.
- An HTML page with none opens in **reader view**: its text, links and picture
  descriptions, without scripts, styles or menus.
- XML (RSS, Atom, OPML) and text (JSON, YAML, CSV, code) open as **source**, in a
  block, up to 1 MB, with control characters removed.
- An image or any other file is a **note** with its type, size and address. It is
  not downloaded, and a terminal cannot show a picture.

## Local sites

Give a path instead of an address to browse a Markdown site on your own file
system, with no web server and no `file://` address:

~~~shell
cmarkbrowser ./          # this folder, starting at index.md
cmarkbrowser notes/a.md  # a file; its site is the folder above with a toc.opml, or its own
~~~

The folder you give is the **site root**. A link in a page is a path: `b.md` is
next to the page, `../c.md` is above it, and `/d.md` is relative to the site
root, as it is on the web. A link to `x.html` opens `x.md` when there is one, and a
link to a folder opens its `index.md`. A link to an `http://` or `https://`
address goes to the web.

Nothing a page says can reach outside the site root: a link that leaves it, by
`..` or through a symlink, is refused, and so is any `file:` address. `]` and `[`
read `.well-known/toc.opml` from the folder, so a site you have not published yet
works. Local pages are not written to the history and cannot be bookmarked.

## Editing

Press `e` to edit the page you are reading in `$VISUAL`, else `$EDITOR`. The
browser steps aside while the editor runs and shows the page again, at the same
place, when you quit it. A local file is edited in place, except the bookmarks
file, which is edited as a copy that you confirm. A page from the web
cannot be saved back, so its source is saved as a new file in your `Downloads`
folder and that copy is edited. Together with local sites this makes a preview
loop: edit, quit the editor, read the result.

## Printing a page

`cmarkbrowser dump ADDRESS` writes the rendered page and a numbered list of its
links to standard output, and `dump -style notty` leaves out the colors:

~~~shell
cmarkbrowser dump -style notty https://rsdoiel.github.io/blog/index.md | less
~~~

## Configuration

cmarkbrowser keeps everything of yours in one directory: `cmarkbrowser.yaml`,
`bookmarks.md`, `history.md` and the memory of the last sync. It is the first of
these that applies:

1. the directory `CMARKBROWSER_DIR` names (made when first needed);
2. `.cmarkbrowser` in the folder you start in (that folder only);
3. `~/.local/share/cmarkbrowser` (`$XDG_DATA_HOME` is used when set; on macOS
   `~/Library/Application Support/cmarkbrowser`, on Windows
   `%LocalAppData%\cmarkbrowser`).

### A workspace

~~~shell
cmarkbrowser init ~/Laboratory
~~~

This writes `~/Laboratory/.cmarkbrowser/cmarkbrowser.yaml`, with every setting
commented out, and never changes a file that is there. `cmarkbrowser init` with
no folder writes the file in whichever directory is in use. Only the folder you
start in is looked at, so set `CMARKBROWSER_DIR` to use the workspace from its
subfolders. Started in that folder, cmarkbrowser now has bookmarks, history and settings of
its own and leaves yours alone. Two things are held back there. Synchronizing
with BonBon needs `bonbon-bookmarks` set in the workspace's
`cmarkbrowser.yaml`, so research bookmarks do not end up in BonBon by accident.
**Build Bookmarks Index Set** needs the workspace to have cmarkfind's own too
(`cmarkfind init` in `.cmarkfind`), or it would replace the index set made from
your own bookmarks.

### Settings

`cmarkbrowser.yaml` is optional, and cmarkbrowser reads it before it fetches
anything. All its settings are optional: `user-agent` is the User-Agent sent with
every request, `cmarkbrowser/VERSION` unless you name another; `db: off` turns
the index off; `bookmarks` and `history` name the Markdown files for `m` and `B`
and for the history, and `history: off` records nothing; `bonbon-bookmarks` is
BonBon's file for `sync-bookmarks`; `style` (dark, light, notty or ascii) and
`width` are the defaults of `dump`. A relative path starts at the directory
that holds the file; `~` is not expanded.

~~~yaml
user-agent: cmarkbrowser/0.0.8 (+https://example.org/about)
bookmarks: reading-list.md
~~~

## Exit codes

| Code | Meaning |
|------|---------|
| 0 | Success. |
| 2 | Bad command line. |
| 1 | `find` found nothing. |
| 65 | `sync-bookmarks` cannot read a file or change it safely, or `import-bookmarks` cannot read the file given; or the page is not text, or its front matter is not valid; or the index file is not an index file or is newer than this program reads. |
| 66 | A file `sync-bookmarks` needs, the file to import or the bookmarks to export is not there; or the page, path or index.md is not there, or `find` has no index to read; or `CMARKFIND_DIR` or `.cmarkfind` has no `cmarkfind.yaml`. |
| 69 | The server cannot be reached. |
| 73 | The `-debug` file or the export cannot be written, or the export's file is already there. |
| 74 | `sync-bookmarks` or `import-bookmarks` could not write. |
| 75 | `sync-bookmarks` found BonBon running, or a file changed after the preview; or the index file is locked. |
| 77 | The operating system refused access to the path. |
| 78 | `cmarkbrowser.yaml` or `cmarkfind.yaml` is wrong, or `sync-bookmarks` was run in a workspace with no `bonbon-bookmarks` key. |

## When something looks wrong

`-debug FILE` appends a log of the session to `FILE`, one JSON object per line:
every key, every address tried with its status and time, and the exit code. It
holds addresses and counts, never page content. Send it with a bug report to
the [issue tracker](https://github.com/rsdoiel/cmarkbrowser/issues).
