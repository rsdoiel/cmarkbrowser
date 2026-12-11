---
title: cmarkbrowser
abstract: |-
  A terminal browser for the Markdown Web inspired by Dave Winer's BonBon: it fetches pages as Markdown, strips HTML, follows links and a site's table of contents, and lets the reader choose how the text looks.
authors:
  - family_name: Doiel
    given_name: R. S.
    id: https://orcid.org/0000-0003-0900-6903



repository_code: https://github.com/rsdoiel/cmarkbrowser
version: 0.0.8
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

date_released: 2026-12-10
---

About this software
===================

## cmarkbrowser 0.0.8

- breaking: settings, bookmarks and history are in one directory (CMARKBROWSER_DIR, .cmarkbrowser, or your data directory), and cmarkfind.yaml names the index file; -db is gone. Read CHANGES.md before upgrading, and sync with BonBon once with v0.0.7 first
- new menus (File, Edit, View, History, Bookmarks, Search, Help), with Open Local File, Open Recent, Save As, Reload, View Source, your bookmarks and safe bookmark editing; q closes a menu or view
- a welcome page for a first start, paste into prompts, Esc cancels loads, downloads and builds, with progress
- fixed: a page could send escape sequences to the terminal
- known limitations: no count for a search or a local build, untried on Windows
- needs cmarkfind v0.0.5 and markdownweb v0.0.12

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
- github.com/rsdoiel/cmarkfind >= 0.0.5
- github.com/rsdoiel/opml >= 0.0.12


## Software Suggestions

- CMTools >= 0.0.46
- Pandoc >= 3.1.11
- GNU Make >= 3
- jq, zip and the GitHub CLI (gh), to cut a release
- Bash or PowerShell


