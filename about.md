---
title: cmarkbrowser
abstract: |-
  A terminal browser for the Markdown Web inspired by Dave Winer's BonBon: it fetches pages as Markdown, strips HTML, follows links and a site's table of contents, and lets the reader choose how the text looks.
authors:
  - family_name: Doiel
    given_name: R. S.
    id: https://orcid.org/0000-0003-0900-6903



repository_code: https://github.com/rsdoiel/cmarkbrowser
version: 0.0.7
license_url: https://www.gnu.org/licenses/agpl-3.0.txt

programming_language:
  - Go >= 1.27.4

keywords:
  - Markdown
  - CommonMark
  - browser
  - TUI
  - BonBon
  - Textcasting

date_released: 2026-12-04
---

About this software
===================

## cmarkbrowser 0.0.7

- sync-bookmarks, and Sync Bookmarks with BonBon in the File menu, keep the Markdown bookmarks file and BonBon's the same in both directions, after a preview; quit BonBon first. Build Bookmarks Index Set makes the bookmarked pages searchable
- bookmarks and history files are found in the working directory when there, else in the configuration directory, and are no longer made in the working directory
- fetches keep a site's pace and obey its signals to stop, and F and Replace Index Set say why they failed and keep the held set
- the open menu is closed off from the page under it; m uses a page's first heading when it has no title
- known limitations: no cancel or progress for a download, pasting into a prompt does nothing, a first start needs an address, sync is untried on Windows
- needs cmarkfind v0.0.4 and markdownweb v0.0.12

## Authors

- [R. S. Doiel](https://orcid.org/0000-0003-0900-6903)






A terminal browser for the Markdown Web inspired by Dave Winer's BonBon: it fetches pages as Markdown, strips HTML, follows links and a site's table of contents, and lets the reader choose how the text looks.

- [License](https://www.gnu.org/licenses/agpl-3.0.txt)
- [Code Repository](https://github.com/rsdoiel/cmarkbrowser)
  - [Issue Tracker](https://github.com/rsdoiel/cmarkbrowser/issues)

## Programming languages

- Go >= 1.27.4




## Software Requirements

- Go >= 1.27.4
- github.com/rsdoiel/frontmatter >= 0.0.1
- github.com/rsdoiel/markdownweb >= 0.0.12
- github.com/rsdoiel/cmarkfind >= 0.0.4
- github.com/rsdoiel/opml >= 0.0.12


## Software Suggestions

- CMTools >= 0.0.46
- Pandoc >= 3.1.11
- GNU Make >= 3
- jq, zip and the GitHub CLI (gh), to cut a release
- Bash or PowerShell


