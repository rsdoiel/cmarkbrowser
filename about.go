package cmarkbrowser

import _ "embed"

/** AboutText is the program's about page, the Markdown that cmt makes from
 * codemeta.json (about.md), embedded so the Help menu's About can show it with
 * no file beside the program. It is generated: run `make generate` after a
 * change to codemeta.json, and a test fails when the two disagree.
 *
 * Example:
 *   fmt.Println(cmarkbrowser.AboutText)
 */
//go:embed about.md
var AboutText string
