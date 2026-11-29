---
title: cmarkbrowser
abstract: |-
  A terminal browser for the Markdown Web inspired by Dave Winer's BonBon: it fetches pages as Markdown, strips HTML, follows links and a site's table of contents, and lets the reader choose how the text looks.
authors:
  - family_name: Doiel
    given_name: R. S.
    id: https://orcid.org/0000-0003-0900-6903



repository_code: https://github.com/rsdoiel/cmarkbrowser
version: 0.0.5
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

date_released: 2026-11-28
---

About this software
===================

## cmarkbrowser 0.0.5

- Menus: : or Alt+letter opens a menu bar (File, Edit, Search, Go, Help); ? opens the keys, with License and About under Help. Rows have mnemonics, show their keys and are greyed with a reason when they do not apply
- S searches one of four targets, chosen with Tab: Page, Site (the index the site publishes), Library (the indexes you keep) or Service (a search service the page offers). Only Service sends your words to another program; a service on another site is asked about first
- The Library: filled, downloaded and referenced index sets. The Search menu downloads, adds as a reference, refreshes and removes a site's published index, each after a question that says what it costs; a failed download leaves the Library as it was; Library Contents lists the sets
- A link to page#heading opens the page at that heading; the results of a set with facets list them as links
- -help index lists twelve topics (menus is new); search and corpus are rewritten
- Needs markdownweb v0.0.7 and cmarkfind v0.0.2 (corpus schema 7: an older program exits 65 on an upgraded file)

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
- github.com/rsdoiel/markdownweb >= 0.0.7
- github.com/rsdoiel/cmarkfind >= 0.0.2


## Software Suggestions

- CMTools >= 0.0.46
- Pandoc >= 3.1.11
- GNU Make >= 3
- jq, zip and the GitHub CLI (gh), to cut a release
- Bash or PowerShell


