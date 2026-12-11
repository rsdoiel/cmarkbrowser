# Changes

v0.0.0 is the prototype, a proof of concept: it shows that a terminal browser
can read the Markdown web and preview a Markdown site. From v0.0.1, if the work
continues, the development status becomes WIP.

## v0.0.9, 2026-12-11

- Fixed: `sync-bookmarks` refused a BonBon file in ISO-8859-1, US-ASCII or windows-1252. It is read, and written back as UTF-8.
- **Import and export bookmarks**, in Markdown or OPML, to move them to and from other programs: `cmarkbrowser import-bookmarks FILE`, `cmarkbrowser export-bookmarks [-opml] [FILE]`, and **File, Import Bookmarks** and **Export Bookmarks**. An import only adds; the verb never replaces a file. A page or folder named `import-bookmarks` or `export-bookmarks` is now opened with `./`. See `cmarkbrowser help bookmarks`.
- **Autolinks are numbered links:** `<https://...>` and `<name@host>` get a `[N]` and can be followed. A `[N]` after link text that ends in code no longer shows as `\[N\]` when the code is emphasised.
- **`cmarkbrowser init [DIR]`** writes a starting `cmarkbrowser.yaml`, every setting commented out. With `DIR` it makes `DIR/.cmarkbrowser`, a workspace; without, it uses `CMARKBROWSER_DIR`, `./.cmarkbrowser` or the default directory. A file that is there is never changed. A page or folder named `init` is now opened as `./init`.

## v0.0.8, 2026-12-10

**Breaking: your files have a new home, and cmarkfind v0.0.5 says where the index is.**

- **One directory** holds `cmarkbrowser.yaml`, `bookmarks.md`, `history.md` and the sync state: the one `CMARKBROWSER_DIR` names, else `.cmarkbrowser` in the working directory, else `~/.local/share/cmarkbrowser` (`$XDG_DATA_HOME` honoured; `~/Library/Application Support/cmarkbrowser` on macOS, `%LocalAppData%\cmarkbrowser` on Windows). The first two make a workspace with its own bookmarks and history.
- **The index file is named by `cmarkfind.yaml`**, found as cmarkfind finds it. `-db`, a file name in the `db` key (now exit 78) and `CMARKFIND_DB` are gone; `db: off` stays.
- In a workspace, synchronizing with BonBon needs `bonbon-bookmarks` set, and Build Bookmarks Index Set needs a `.cmarkfind` or `CMARKFIND_DIR` too.
- `B` says why the bookmarks file it shows is the one in use.
- Text can be pasted into a prompt (an address, a search). Control characters are dropped; line breaks are removed from an address and become spaces in a search.
- **New menus:** File, Edit, View, History, Bookmarks, Search and Help (Alt with F, E, V, H, B, S or P). Go is now History; Find and the match rows are in Edit; the bookmark rows are in Bookmarks; Build Index Set from This Site is in Search, Indexer. Open Address is now Open URL.
- **File, Open Local File** opens a typed path, with Tab completion. **Open Recent** lists History and the ten web pages last visited. **Save As** writes the page's Markdown to a typed path and asks before replacing a file. Open URL still never reads a file.
- **Your bookmarks are on the Bookmarks menu**, nested lists as submenus, the first ten rows of each by 1 to 9 and 0. A menu taller than the window scrolls.
- **Edit your bookmarks safely.** Edit Bookmarks (and `e` on the bookmarks page) edits a copy, lists what was added, retitled and removed, and asks before taking it. Edit This Bookmark changes the label or address of the focused one in a dialog.
- **A first start works.** With no URL and no history cmarkbrowser opens a welcome page, where before it stopped with `a URL is needed`. The page is built in and fetches nothing until you follow a link.
- **View, Reload** fetches the page again in place. **View, View Source** shows its Markdown, front matter included.
- `q` closes a menu or a view, and goes back from the bookmarks and history pages, where before it quit. The footer says which.
- Fixed: a page could send escape sequences to the terminal, in its text, its title or a character reference such as `&#27;`, which could set the window title, move the cursor or restyle the screen. Only the browser's own colours and hyperlinks reach it now.
- **Esc cancels** a page or search on its way, and a download or a build. The status line counts the files and bytes of a download and the pages of a build from the web. A cancelled download keeps what it fetched, so the next one resumes.
- Fixed: a page that arrived after the window size was known stayed drawn at 80 columns.
- Needs cmarkfind v0.0.5.

Known limitations:

- A search, and a build of a local site, show no count.
- In a window of 40 columns the end of a progress line, with `Esc cancels`, is cut off, and so is the reason of a greyed menu row (its letter shows it in the status line).
- Nothing asks before Esc cancels a long build.
- The new settings directory, and synchronizing with BonBon, are untried on Windows.

What to do when upgrading from v0.0.7:

- **If you synchronize with BonBon, run `cmarkbrowser sync-bookmarks` with v0.0.7 first.** A moved bookmarks file syncs as new, so what one side deleted since the last sync would come back.
- **Move your files.** From `~/.config/cmarkbrowser` (Linux) to `~/.local/share/cmarkbrowser`, move `cmarkbrowser.yaml`, `bookmarks.md` and `history.md`. On Windows, from `%AppData%\cmarkbrowser` to `%LocalAppData%\cmarkbrowser`. On macOS the directory is the same. Old files are not read; a note names them at startup.
- **A `bookmarks.md` or `history.md` in a working directory** is no longer used by itself. Move it into a `.cmarkbrowser` directory there, or name it with the `bookmarks` or `history` key.
- **Rename cmarkfind's `corpus.db` to `index.db`** (in `~/.local/share/cmarkfind` on Linux), or write `index_file: corpus.db` in `cmarkfind.yaml`. The old name is not looked for.
- **Replace `-db FILE`, `CMARKFIND_DB` and `db: FILE`** with `index_file` in `cmarkfind.yaml`.

## v0.0.7, 2026-12-04

- Two new File menu rows. **Sync Bookmarks with BonBon** shows the preview in place of the page; `y` applies it. **Build Bookmarks Index Set** builds the index set `bookmarks` from the pages the bookmarks file links to, in the background.
- **`cmarkbrowser sync-bookmarks`** synchronizes the bookmarks file with BonBon's `bookmarks.opml` in both directions: additions, new titles and deletions, after a preview and one question. Quit BonBon first. Both files are backed up. A new configuration key, `bonbon-bookmarks`, names BonBon's file. New exit status 74: a write failed. See `cmarkbrowser help bookmarks`.
- Sync works with the file BonBon saves when nothing in its bookmarks outline is expanded. It was refused as losing part of the file, because of an empty `<expansionState>`.
- Sync is safer when BonBon is open. On macOS a running BonBon is now found, so a sync that would change its file writes nothing. When BonBon has saved over the last sync, what is gone is listed and you choose to restore or delete it before any change is listed.
- **m** bookmarks a Markdown page with no front matter title under its first heading, not its address.
- The open menu ends in a line across the window, so the lines of the page under it, such as the entries of the history page, no longer look like menu rows.
- Fixed since v0.0.6: with the history off, **H** said to start with `-history FILE`, an option that no longer exists, and the Go menu said `no history yet`. Both now say the history is off.
- **Where the bookmarks and history files are:** the file named by the `bookmarks` or `history` key, else `bookmarks.md` or `history.md` in the working directory when it exists, else the file in the configuration directory (`~/.config/cmarkbrowser` on Linux), which is made when first needed, readable only by you. Before, a missing file was made in the working directory. Nothing is moved.
- Fixed since v0.0.6: **F** and `cmarkfind indexer build` refused a local site reached through a symbolic link.
- Next and previous say why when a site's answer stops the lookup of its table of contents; they said that no table of contents lists the page.
- The help and manuals say where the configuration file is on macOS and Windows.
- **F** obeys a site's signals to stop: it builds with strict `robots.txt` handling, as the other fetches of a published index do. The status line says why a build did not happen (`build stopped, nothing written`, or `not built from ...` with the count of failures and the first error); it said `built 0 pages ...; 1 failed`. A site whose `robots.txt` allows none of its listed pages is reported as such, and an index set held for it is removed. When a site answers 429 or 503 while its table of contents is being looked up, the status line says so; it said that no table of contents lists the page. The lookup, for **F** and for next and previous, now asks nothing more of such a site.
- Fixed since v0.0.6: after the first search of a site's unstored index, a search that needed another file failed with `context canceled`.
- Fixed since v0.0.6: a **Replace Index Set…** that failed partway left no index set; the held one is now kept.
- The probe a first search makes of a site (**S**, or opening the Search menu) keeps the site's pace and obeys its `robots.txt` for every request, and asks nothing more of a site that says to stop; what it asked about search services was neither paced nor held to `robots.txt`. The probe therefore takes a few seconds.
- A published index is read at the site's pace.
- Needs cmarkfind v0.0.4 and markdownweb v0.0.12. A bookmark whose title is `x` or blank is no longer taken for a task list checkbox when the bookmarks index set is built.

Known limitations:

- A download, refresh or search that is fetching cannot be cancelled, and shows no count of how far it is.
- Pasting into a prompt (an address, a search) does nothing.
- A first start, with no history, needs an address on the command line.
- Synchronizing with BonBon has been tried on Linux and macOS, not on Windows, where cmarkbrowser cannot tell whether BonBon is running and asks.

## v0.0.6, 2026-12-01

- **Verbs replace the mode options (experimental software: the old options are gone, with no aliases):** `cmarkbrowser [open] [URL|PATH]`, `dump [-style NAME] [-width N] URL|PATH`, `find QUERY`, `help [TOPIC]`, `version` and `license` replace `-dump`, `-find`, `-help`, `-version` and `-license` (`-h`, `-v` and `-l` still work). `-db FILE` and `-debug FILE` go before the verb or after it. `-corpus`, `-no-corpus`, `-style` and `-width` are removed from the command line: the configuration file's `db` key (it was `corpus`; a file that still has `corpus` is an error, and `db: off` turns the index sets off), `style` and `width` keys set them, and `dump -style` and `dump -width` override. The configuration file also names `bookmarks` and `history`. The `corpus` help topic is `db`.
- **cmarkfind is pinned at its schema 9** (no stored pages). `F` builds the index set of the site being read from every page of its table of contents each time (a local site whole); there is no batch, no "F for more" and no count of pages not fetched yet in a status line or a results page. The corpus file must be read and written by a cmarkfind of the same schema: install the two together.

- **One vocabulary with cmarkfind:** menus, prompts and messages say index set (a manifest and its partial indexes) and collection, not library or fill. The Search menu's Library submenu is now Indexer and also holds the two refresh rows; its rows are Download Index Set…, Reference Index Set…, Refresh Index Set, Refresh All Index Sets, Delete Index Set… and Index Sets (it was Library Contents). File > Fill Corpus from This Site is Build Index Set from This Site (key F unchanged). The search prompts are `search all index sets (N index sets)` and `search index set (HOST)`. Keys, options, the `corpus:` address and the in-app help are unchanged.
- **Replace Index Set…** is new in the Indexer submenu: it asks, asks the site for the manifest the index set recorded (so a site that stopped publishing leaves it as it was), then deletes the index set and downloads or references it again; a downloaded one stays downloaded and a referenced one stays referenced. A built one is greyed, as for Refresh. The message for an index set built here names `cmarkfind indexer delete`. cmarkfind is pinned at the commit that has schema 8 (pins and tags tables dropped), so a database file opened by this version cannot be opened by an older cmarkbrowser or cmarkfind.

## v0.0.5, 2026-11-28

- **Menus:** `:` or Alt+letter opens a menu bar (File, Edit, Search, Go, Help); `?` opens the help, Esc closes either. Rows have mnemonics, show the key that does the same thing, and are greyed with a reason when they do not apply. Help also has About (made from codemeta.json) and License. The footer reads `: menu  ? help  q quit`.
- **`S` searches one of four targets:** Page, Site, Library or Service. `S` replaces the footer with a prompt, Tab cycles the targets, Enter runs and Esc abandons; `/` still opens it on Page. Only Service sends the query words to another program; Site and Library fetch index files at most. What a site offers is probed once per site per run, on the first `S` or when the Search menu opens, never when a page loads. A search service on another origin is asked about first.
- **The Library** is the set of indexes held locally: filled, downloaded (a copy of a site's published index; nothing is sent when you search it) and referenced (only the manifest; each search fetches files). The Search menu downloads, adds as a reference, refreshes and removes a site's index, and Refresh All checks them all and asks once. Every download first asks `download about N files, at least X, from HOST? (y/n)`. A failed download or refresh leaves the Library as it was. Library Contents lists the sets.
- `-help index` lists twelve topics: `menus` is new, and `search` and `corpus` are rewritten for the search targets and the Library.
- markdownweb is v0.0.7 and cmarkfind is v0.0.2. cmarkfind v0.0.2 moves the corpus to schema 7 and a partitioned index; an older cmarkfind or cmarkbrowser exits 65 on a file it has upgraded.
- A link to `page#heading` opens the page with that heading at the top. The heading's fragment is its slug by markdownweb's `slug` package (GitHub's rule, repeats numbered `-1`, `-2`). Links to a heading that is not found open at the top, as before.
- The heading a fragment names is found more reliably: a one-line heading must match the whole rendered line, so a body line that only starts with the same words no longer wins; Setext headings (an `===` or `---` underline) count as headings and take part in the `-1`, `-2` numbering of repeats; `_emphasis_` and `__strong__` in a heading are ignored when slugging, as GitHub does, while `snake_case` keeps its underscore. A Setext heading that spans several lines is still not recognised.
- markdownweb is pinned at v0.0.6.
- **Facets in search results:** when a set defines facets (`cmarkfind set fields`), the results page lists them under Facets before the Results list, each value a link such as `go (23)`. Following one runs the query narrowed to that value, with its own facets; `b` returns to the page it came from. Facet links take the first link numbers, so the first hit's number follows them. A set with no facets shows the page as before. `-find` prints the same page. cmarkfind is v0.0.2.

## v0.0.4, 2026-11-26

- **Corpus search and fill** (cmarkbrowser DR-0003, with cmarkfind): `S` asks for a query and shows the results of a cmarkfind corpus as a page (numbered links, matching text, how many listed pages are not fetched yet; `b` runs the query again). `F` fills the corpus from the site being read, one batch of 25 pages per press (a local site whole); nothing is added unless `F` is pressed. `-corpus FILE`, the `corpus` key and `CMARKFIND_DB` name the file, cmarkfind's default otherwise; `-no-corpus` turns it off. `-find QUERY` prints the results page for scripts (exit 0 matches, 1 none, 66 no corpus, 65 not a corpus). Stored text is escaped so a result can make no link of its own. This adds cmarkfind v0.0.1 (and its pure-Go SQLite driver, no cgo) as a dependency.
- markdownweb is v0.0.5.
- `-help index` lists eleven help topics, and `-help TOPIC` shows one: reading, neighbours, search, corpus, bookmarks, local, editing, files, debug, config and exit-status. Each is a section 7 manual page, `cmarkbrowser-TOPIC.7.md`, written by `make build` and installed with the man pages. The `-help` page has a SEE ALSO that lists them. `-help` with a URL after it (it used to print the help) is now a usage error unless the word is a topic.
- `]` and `[` pass over a neighbour with nothing at its address (a non-2xx answer or none), as BonBon does (markdownweb DR-0004 Q1). Each address is asked about once and the answer is remembered; at most 12 candidates are tried per key press. Web pages only; a local site already skipped missing files.

## v0.0.3, 2026-11-26

- **Behaviour change:** `]` and `[` on a page that names no `urlPrev` and `urlNext` follow BonBon's rule (markdownweb v0.0.4, DR-0004): the outline is one flat list, previous is the line above, next the line below, and the ends wrap. Arrows no longer stop at the end of a group, cross-group steps are allowed, and a list with calendar outlines is no longer reversed (the line below is next, the older day in a newest-first file). A site included in the outline is a list of its own: its first and last pages wrap inside it. A page that names its neighbours in front matter is unchanged. A neighbour with nothing at its address is not skipped yet.
- markdownweb is v0.0.4 (it was v0.0.3): requests go through its polite fetcher. The User-Agent was Go's `Go-http-client/1.1`; it is now `cmarkbrowser/VERSION`, or the `user-agent` setting in `~/.config/cmarkbrowser/cmarkbrowser.yaml`. A missing file is fine; one that is there and wrong exits 78. The file is read before anything is fetched. New package `internal/config`; `gopkg.in/yaml.v3` is now a direct dependency.

- The page, toc, local, reader and debuglog packages now come from github.com/rsdoiel/markdownweb (v0.0.1), shared with cmarkfind and antennaApp. The table of contents is read through github.com/rsdoiel/opml. No change of behaviour.
- Front matter and `{{page.NAME}}` macros now come from github.com/rsdoiel/frontmatter (v0.0.1), the module antennaApp and others share. Changes you may notice:
  - a front matter block can also be closed by a `...` line;
  - a block that is never closed no longer passes silently: the whole file is shown and the status line (and `-dump`, on standard error) says it is not closed;
  - a page's line endings are kept as they were (a CRLF page is no longer rewritten);
  - a bare date in a macro shows as `2026-11-19`, not `2026-11-19 00:00:00 +0000 UTC`;
  - a macro value that begins like a heading or a list (`# `, `- `, `1. `) is shown as text, not as markup;
  - the expanded `title` is a link when the page has a `link` value (http, https, mailto or relative; anything else is ignored and noted).
- goldmark is now v1.8.7. A bare address followed by `)` in text (`(see https://example.org/x).`) now keeps the `)` out of the address, as GitHub does.
- Needs Go 1.27.4 (the frontmatter module's minimum).
- Includes are deliberately not supported: they are a server-side step.

## v0.0.0 — 2026-11-20 (prototype)

### Added

- **Reading the Markdown web.** `cmarkbrowser ADDRESS` fetches a page with BonBon's
  `Accept: text/markdown, text/x-opml`, removes the front matter and any HTML,
  fills in `{{page.NAME}}` macros, and shows it in a terminal viewer with
  numbered links. Tab and Shift-Tab focus a link, Enter or a typed number
  follows it, `b` and `f` go back and forward, `/` searches with `n` and `N`.
  `-dump` prints the rendered page and its links.
- **The next and previous page.** `]` and `[` use a page's `urlNext` and
  `urlPrev`, else the site's `/.well-known/toc.opml`: the site root first, then
  the folders down to the page, with same-site includes merged, and the
  direction of calendar outlines read from their names.
- **Links that are not pages.** An HTML page with no Markdown copy opens in
  reader view. XML and text open as source in a block (control characters
  removed, cut at 1 MB). An image or other file is a note, not downloaded.
  A link into the HTML site named by `urlMirrorOf` in `bonbon.json` opens the
  Markdown copy when it exists.
- **Bookmarks and history.** `m` adds the page to `bookmarks.md` and `B` opens
  it. Every web page visited is written to `history.md`, newest first, 500
  kept; `H` opens it, and with no address the browser starts from it.
  `-no-history` turns it off, `-history FILE` names another file.
- **`o` opens an address** without leaving the browser.
- **`e` edits the page** in `$VISUAL` or `$EDITOR`. A local file is edited in
  place and reloaded afterwards; a remote page is saved as a copy in the
  Downloads folder and the copy is edited.
- **Local sites.** `cmarkbrowser ./` browses a folder with no server and no
  `file://` address. Links are paths inside the site root (`/` is the root);
  anything that leaves it, by `..` or a symlink, and any `file:` address is
  refused. `]` and `[` read the folder's `.well-known/toc.opml`. Local pages are
  not recorded in the history and cannot be bookmarked (DR-0001).
- **Exit codes** follow workspace DR-0003: 2, 65, 66, 69, 70, 73 and 77.
- **Documentation** as a Markdown site for BonBon browsers and an HTML website:
  User Manual, Command Reference, BonBon, INSTALL and About, with
  `/.well-known/toc.opml` and an `index.md`.
- **A Makefile and release scripts** for Linux (x86_64, aarch64), macOS
  (x86_64, arm64) and Windows (x86_64, arm64).

### Known gaps

- There is no `-help index` and no per-topic help pages; the program has one
  help page and one man page.
- No configuration file, and `history.md` and `bookmarks.md` live in the folder
  cmarkbrowser is started from (TODO).
- Images are not shown, and `urlSearch` in `bonbon.json` is not used.
- Windows and macOS builds are cross-compiled but have not been run.
