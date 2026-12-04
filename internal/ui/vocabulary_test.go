package ui

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// The tests of cmarkfind PL-0001 (vocabulary phase 1: labels). An index set is
// a manifest plus its partial indexes; a collection is one or more index sets;
// corpus means unindexed Markdown documents only; library and fill are retired
// as labels. Verbs, flags, addresses, JSON keys and help text are other phases.

// labelsNow is T1: every menu row, as the menu bar is drawn, in order.
func menuLabels(items []menuItem, prefix string, out *[]string) {
	for _, it := range items {
		if it.Sep {
			continue
		}
		*out = append(*out, prefix+it.Label)
		menuLabels(it.Sub, prefix+it.Label+" ▸ ", out)
	}
}

func TestTheSearchAndFileMenusUseTheIndexSetVocabulary(t *testing.T) {
	var got []string
	for _, md := range defaultMenus() {
		if md.Name == "File" || md.Name == "Search" {
			menuLabels(md.Items, md.Name+" ▸ ", &got)
		}
	}
	want := []string{
		"File ▸ Open Address…",
		"File ▸ Bookmark This Page",
		"File ▸ Sync Bookmarks with BonBon",
		"File ▸ Build Index Set from This Site",
		"File ▸ Build Bookmarks Index Set",
		"File ▸ Quit",
		"Search ▸ Search…",
		"Search ▸ Find in This Page…",
		"Search ▸ Next Match",
		"Search ▸ Previous Match",
		"Search ▸ Indexer",
		"Search ▸ Indexer ▸ Download Index Set…",
		"Search ▸ Indexer ▸ Reference Index Set…",
		"Search ▸ Indexer ▸ Refresh Index Set",
		"Search ▸ Indexer ▸ Refresh All Index Sets",
		"Search ▸ Indexer ▸ Replace Index Set…",
		"Search ▸ Indexer ▸ Delete Index Set…",
		"Search ▸ Indexer ▸ Index Sets",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("menu rows:\n got %q\nwant %q", got, want)
	}
}

func TestTheKeyOfTheBuildRowIsStillF(t *testing.T) {
	for _, md := range defaultMenus() {
		for _, it := range md.Items {
			if it.Label == "Build Index Set from This Site" && it.Key != "F" {
				t.Errorf("the key is %q, want F until phase 2", it.Key)
			}
		}
	}
}

func TestTheSearchPromptsNameTheTarget(t *testing.T) {
	m := Model{}
	m.findPrompt, m.libSets = true, 3
	if got := m.searchFooter(); !strings.HasPrefix(got, "search all index sets (3 index sets): ") {
		t.Errorf("collection prompt %q", got)
	}
	m.libSets = 1
	if got := m.searchFooter(); !strings.HasPrefix(got, "search all index sets (1 index set): ") {
		t.Errorf("collection prompt for one %q", got)
	}
	m = Model{}
	m.sitePrompt, m.siteHeld = true, true
	if got := m.searchFooter(); !strings.HasPrefix(got, "search index set (") || strings.Contains(got, "library") {
		t.Errorf("held index set prompt %q", got)
	}
	m.siteHeld = false
	if got := m.searchFooter(); !strings.HasPrefix(got, "search index set (") || !strings.Contains(got, "fetched as needed") {
		t.Errorf("remote index set prompt %q", got)
	}
}

func TestTheIndexSetPageIsCalledIndexSets(t *testing.T) {
	m := Model{}
	md := m.libraryMarkdown()
	if !strings.HasPrefix(md, "# Index sets\n") {
		t.Errorf("page %q", md)
	}
	if !strings.Contains(md, "There are no index sets yet.") {
		t.Errorf("empty page %q", md)
	}
}

func TestSourceWordsAreBuiltDownloadedReferenced(t *testing.T) {
	if sourceWords[sourceLocal] != "built" || sourceWords[sourceMirror] != "downloaded" || sourceWords[sourceReference] != "referenced" {
		t.Errorf("sourceWords %v", sourceWords)
	}
}

// retired is T2: the words no label may use. Each is matched as a whole word,
// any case; "set" and "sets" are matched only when not "index set(s)".
var retired = regexp.MustCompile(`(?i)\b(library|libraries|fill|fills|filled|filling|corpus|sets?)\b`)
var indexSet = regexp.MustCompile(`(?i)index sets?`)

// kept lists the string literals that must keep a retired word, each with its
// reason. A literal matches when it contains the text.
var kept = []struct{ text, why string }{
	{"index:", "the address scheme"},
	{"github.com/", "an import path"},
	{"search.corpus", "a debug event name is a key, not a label"},
	{"library:contents", "an internal page address, not shown"},
	{"cmarkbrowser/", "a user-agent string"},
}

func TestNoLabelUsesARetiredWord(t *testing.T) {
	files, _ := filepath.Glob("*.go")
	fset := token.NewFileSet()
	var bad []string
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		af, err := parser.ParseFile(fset, f, src, 0) // comments are not labels
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(af, func(n ast.Node) bool {
			bl, ok := n.(*ast.BasicLit)
			if !ok || bl.Kind != token.STRING {
				return true
			}
			s, err := strconv.Unquote(bl.Value)
			if err != nil {
				return true
			}
			text := indexSet.ReplaceAllString(s, "")
			if !retired.MatchString(text) {
				return true
			}
			if s == "library" {
				return true // the internal name of the target and of the info page, never shown
			}
			for _, k := range kept {
				if strings.Contains(s, k.text) {
					return true
				}
			}
			bad = append(bad, fset.Position(bl.Pos()).String()+": "+strconv.Quote(s))
			return true
		})
	}
	sort.Strings(bad)
	if len(bad) > 0 {
		t.Errorf("%d literals use a retired word:\n%s", len(bad), strings.Join(bad, "\n"))
	}
}

// DR-0021 item 14: Page is unavailable while no page is being viewed (the
// first load has not arrived or failed), so Tab skips it.
func TestPageIsNotATargetWhenNoPageIsLoaded(t *testing.T) {
	m := Model{}
	if m.targetAvailable(targetPage) {
		t.Error("Page is available with no page loaded")
	}
	m = midHistory(t)
	if !m.targetAvailable(targetPage) {
		t.Error("Page is not available with a page loaded")
	}
}
