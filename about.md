---
title: cmarkbrowser
abstract: |-
  A terminal browser for the Markdown Web inspired by Dave Winer's BonBon: it fetches pages as Markdown, strips HTML, follows links and a site's table of contents, and lets the reader choose how the text looks.
authors:
  - family_name: Doiel
    given_name: R. S.
    id: https://orcid.org/0000-0003-0900-6903



repository_code: https://github.com/rsdoiel/cmarkbrowser
version: 0.0.6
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

date_released: 2026-12-01
---

About this software
===================

## cmarkbrowser 0.0.6

- the command line uses verbs: open (the default), dump, find, help, version and license replace -dump, -find, -help, -version and -license; -db and -debug go before or after the verb, and style, width, bookmarks, history and db are keys of the configuration file (db was corpus)
- menus, prompts and messages say index set, not library or fill: the Search menu's Indexer submenu downloads, references, refreshes, replaces and deletes index sets, and Replace Index Set is new
- F builds the index set of the site being read from every page of its table of contents each time; there is no batch
- needs cmarkfind v0.0.3 (index file schema 9: an older cmarkfind or cmarkbrowser exits 65 on the file, so install the two together) and markdownweb v0.0.7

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
- github.com/rsdoiel/cmarkfind >= 0.0.3


## Software Suggestions

- CMTools >= 0.0.46
- Pandoc >= 3.1.11
- GNU Make >= 3
- jq, zip and the GitHub CLI (gh), to cut a release
- Bash or PowerShell


