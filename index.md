# cmarkbrowser

A terminal browser for the Markdown web, after Dave Winer's
[BonBon](https://github.com/scripting/bonBon/). It fetches a page as Markdown,
strips the HTML in it, follows its links and its site's table of contents, and
lets you choose how the text looks. It also browses a Markdown site on your own
file system, with no web server, to preview a site and edit it.

BonBon's idea is that a web page can be a Markdown file. HTML in a page is
stripped, a page cannot bring its own styling or scripts, and the reader
chooses how text looks. A site's table of contents is an OPML file at
`/.well-known/toc.opml`, and a page is asked for with
`Accept: text/markdown, text/x-opml`. cmarkbrowser is a second, terminal
sized reader for the same pages, and a way to test what
[antennaApp](https://github.com/rsdoiel/antennaApp) publishes for them.

## Status

v0.0.9 is a work in progress (WIP), and it works: you can read the Markdown web
with it today.

- Open a page: `cmarkbrowser https://rsdoiel.github.io/blog/index.md`, or start it with nothing and it opens your history or, the first time, a welcome page.
- Menus after BonBon's (File, Edit, View, History, Bookmarks, Search, Help): `:` opens them.
- Follow links with Tab and Enter, or by number; back, forward, search, bookmarks,
  history, the next and previous page from the site's table of contents.
- Browse a folder as a site: `cmarkbrowser ./`.
- Keep your bookmarks, a Markdown list of links, the same as [BonBon](bonbon.md)'s with `cmarkbrowser sync-bookmarks`, and search the text of the pages they link to. Move bookmarks to and from other programs, as Markdown or OPML, with `import-bookmarks` and `export-bookmarks`.
- Edit the page you are reading in your own editor with `e`.
- Search with `S`: the page, the site's published index set, all your index sets, or a search service the site offers (only a service is sent your words). `F` builds an index set of the site you are reading; the Indexer submenu downloads, references and refreshes published ones. The index sets are [cmarkfind](https://github.com/rsdoiel/cmarkfind)'s (`cmarkbrowser find QUERY` for scripts).

The [User Manual](user_manual.md) says how, the
[Command Reference](command_reference.md) lists every key and option, and
[BonBon](bonbon.md) says how cmarkbrowser and BonBon differ.

## This documentation is a Markdown site too

These pages are published twice from the same source: as an HTML website, and
as Markdown for BonBon browsers and cmarkbrowser. Every page has a `.md`
address beside its `.html` address, the site's home page is `index.md`, and the
table of contents is `/.well-known/toc.opml`. Read it in a terminal:

~~~shell
cmarkbrowser https://rsdoiel.github.io/cmarkbrowser/
~~~

### Authors

- Doiel, R. S.

## Software Requirements

- Go >= 1.27.4
- cmarkfind v0.0.5, if you use the `cmarkfind` program on the same index sets

## Related resources

- [INSTALL](INSTALL.md)
- [Change log](CHANGES.md)
- [About](about.md)
- [BonBon charter](https://github.com/scripting/bonBon/blob/main/docs/charter.md)
- [Textcasting](https://textcasting.org/)
- [Getting Help, Reporting bugs](https://github.com/rsdoiel/cmarkbrowser/issues)
- [LICENSE](https://www.gnu.org/licenses/agpl-3.0.en.html)
