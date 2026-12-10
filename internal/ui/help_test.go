package ui

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/rsdoiel/cmarkbrowser"
)

// The tests of cmarkbrowser DR-0006 items 6 and 7 (M2): the help screen, About
// and License, and the footer that always starts with `: menu  ? help  q quit`.
// Seams the code must provide: Model.infoOpen (help, About or License is
// showing), keyHelp (the keys outside the menus, each with the key names
// `key` tests for in Literals), and cmarkbrowser.AboutText.

const footBase = `menu ":"  help "?"  quit "q"`

func footerOf(m Model) string { return lines(m)[len(lines(m))-1] }

// ---- the footer ----

func TestTheFooterStartsWithMenuHelpAndQuitAtAnyWidth(t *testing.T) {
	for _, w := range []int{80, 40, 30} {
		states := map[string]func() Model{
			"idle": func() Model { return narrow(midHistory(t), w, 24) },
			"a link focused": func() Model {
				m := narrow(midHistory(t), w, 24)
				m, _ = pk(t, m, "tab")
				return m
			},
			"matches shown": func() Model {
				m := narrow(midHistory(t), w, 24)
				m, _ = pk(t, m, "/", "h", "o", "m", "e", "enter")
				m.status = "" // the search says "match 1 of 1" as a status; once it clears the matches show beside the keys
				return m
			},
		}
		for name, mk := range states {
			f := footerOf(mk())
			if !strings.HasPrefix(f, footBase) {
				t.Errorf("width %d, %s: footer %q does not start with %q", w, name, f, footBase)
			}
			if n := len([]rune(f)); n > w {
				t.Errorf("width %d, %s: footer is %d wide", w, name, n)
			}
		}
	}
}

func TestTheFooterNoLongerListsTheKeysOrHintsAtSearch(t *testing.T) {
	s := newSearchSite(t, map[string]string{"/a.md": descLink})
	m := withCorpus(openAt(t, s.URL+"/a.md"), corpusFile(t))
	f := footerOf(m)
	for _, gone := range []string{"Tab focus link", "S find", "F fill", "S search", "b back", "m bookmark"} {
		if strings.Contains(f, gone) {
			t.Errorf("the footer still says %q: %q", gone, f)
		}
	}
	if !strings.Contains(f, "%") {
		t.Errorf("the scroll position is missing: %q", f)
	}
}

func TestAStatusMessageReplacesTheFooterAndItComesBack(t *testing.T) {
	m := narrow(midHistory(t), 80, 24)
	m.status = "something happened"
	if f := footerOf(m); f != "something happened" {
		t.Errorf("footer %q", f)
	}
	m.status = ""
	if f := footerOf(m); !strings.HasPrefix(f, footBase) {
		t.Errorf("the footer did not come back: %q", f)
	}
}

func TestPromptsStillTakeTheWholeFooter(t *testing.T) {
	m := narrow(midHistory(t), 80, 24)
	m, _ = pk(t, m, "o", "x")
	if f := footerOf(m); !strings.HasPrefix(f, "open: x") {
		t.Errorf("footer %q", f)
	}
	m, _ = pk(t, m, "esc", "/", "q")
	if f := footerOf(m); !strings.HasPrefix(f, "search page: q") {
		t.Errorf("footer %q", f)
	}
}

// ---- help ----

func TestQuestionMarkOpensHelpListingEveryKeyAndEscClosesIt(t *testing.T) {
	m := narrow(midHistory(t), 100, 200) // tall enough to show it all
	before, off := snap(m), m.vp.YOffset()
	m, _ = pk(t, m, "?")
	if !m.infoOpen() {
		t.Fatal("? did not open the help")
	}
	out := plain(m.View().Content)
	for _, md := range defaultMenus() {
		if !strings.Contains(out, md.Name) {
			t.Errorf("help lacks the menu %s", md.Name)
		}
		for _, it := range md.Items {
			if it.Sep {
				continue
			}
			row := ""
			for _, l := range strings.Split(out, "\n") {
				if strings.Contains(l, it.Label) {
					row = l
				}
			}
			if row == "" {
				t.Errorf("help lacks %s ▸ %s", md.Name, it.Label)
			} else if it.Key != "" && !strings.Contains(row, it.Key) {
				t.Errorf("help does not show the key %q of %s: %q", it.Key, it.Label, row)
			}
		}
	}
	for _, kh := range keyHelp {
		if !strings.Contains(out, kh.Keys) {
			t.Errorf("help lacks the keys %q", kh.Keys)
		}
	}
	m, _ = pk(t, m, "esc")
	if m.infoOpen() {
		t.Fatal("Esc did not close the help")
	}
	after := snap(m)
	if after != before || m.vp.YOffset() != off {
		t.Errorf("the page changed: %+v then %+v", before, after)
	}
	if len(m.hist) != 3 {
		t.Errorf("the help is in history: %d entries", len(m.hist))
	}
}

func TestHelpTakesNoKeyFromThePageAndScrolls(t *testing.T) {
	m := narrow(midHistory(t), 80, 8)
	before := snap(m)
	m, _ = pk(t, m, "?")
	top := plain(m.View().Content)
	m, _ = pk(t, m, "down", "down", "down", "down", "down", "down")
	if plain(m.View().Content) == top {
		t.Error("the help did not scroll")
	}
	m, _ = pk(t, m, "o", "b", "f", "/", "S", "m", "1", "[", "]", ":", "tab")
	if m.addrPrompt || m.prompt || m.findPrompt || m.num != "" || m.menuOpen() {
		t.Errorf("a key reached the page or menu from the help: addr=%v prompt=%v find=%v num=%q menu=%v", m.addrPrompt, m.prompt, m.findPrompt, m.num, m.menuOpen())
	}
	m, _ = pk(t, m, "esc")
	after, b := snap(m), before
	after.status, b.status = "", ""
	if after != b {
		t.Errorf("the page moved under the help: %+v then %+v", b, after)
	}
}

func TestQuestionMarkTwiceStaysOpenAndFromAMenuClosesTheMenu(t *testing.T) {
	m := narrow(midHistory(t), 100, 30)
	m, _ = pk(t, m, "?", "?")
	if !m.infoOpen() {
		t.Error("a second ? closed or toggled the help")
	}
	m, _ = pk(t, m, "esc")
	if m.infoOpen() {
		t.Error("Esc once should close it")
	}
	m, _ = pk(t, m, "alt+h", "?")
	if m.menuOpen() || !m.infoOpen() {
		t.Errorf("? in a menu: menu=%v help=%v", m.menuOpen(), m.infoOpen())
	}
}

func TestQClosesTheHelpAndCtrlCQuitsFromIt(t *testing.T) {
	m := narrow(midHistory(t), 100, 30)
	o, quit := pk(t, m, "?", "q")
	if quit || o.infoOpen() {
		t.Errorf("q in the help: quit=%v open=%v", quit, o.infoOpen())
	}
	_, quit = pk(t, m, "?", "ctrl+c")
	if !quit {
		t.Error("ctrl+c did not quit from the help")
	}
}

func TestTheHelpFooterSaysHowToLeave(t *testing.T) {
	m, _ := pk(t, narrow(midHistory(t), 80, 24), "?")
	f := footerOf(m)
	if !strings.Contains(f, "q or Esc close") {
		t.Errorf("footer %q", f)
	}
}

// ---- the Help menu, About and License ----

func TestTheHelpMenuHoldsKeysLicenseAndAbout(t *testing.T) {
	var help *menuDef
	for i, md := range defaultMenus() {
		if md.Name == "Help" {
			help = &defaultMenus()[i]
		}
	}
	if help == nil || help.Mnemonic != 'p' {
		t.Fatalf("no Help menu with Alt+P: %+v", help)
	}
	got := map[string]rune{}
	for _, it := range help.Items {
		got[it.Label] = it.Mnemonic
	}
	if got["Keys"] != 'k' || got["License"] != 'l' || got["About cmarkbrowser"] != 'a' {
		t.Errorf("Help rows and mnemonics: %v", got)
	}
	m := narrow(midHistory(t), 100, 30)
	m, _ = pk(t, m, "alt+p")
	if !strings.Contains(bar(m), "[Help]") || !strings.Contains(strings.Join(lines(m), "\n"), "About cmarkbrowser") {
		t.Errorf("Alt+P: bar %q", bar(m))
	}
	if !strings.Contains(bar(m), "Search") || strings.Index(bar(m), "Search") > strings.Index(bar(m), "Help") {
		t.Errorf("Help should be last: %q", bar(m))
	}
}

func TestKeysLicenseAndAboutOpenFromTheMenu(t *testing.T) {
	for letter, want := range map[string]string{
		"k": "File",
		"l": "GNU AFFERO GENERAL PUBLIC LICENSE",
		"a": cmarkbrowser.Version,
	} {
		m := narrow(midHistory(t), 100, 200)
		m, _ = pk(t, m, "alt+p", letter)
		if !m.infoOpen() || m.menuOpen() {
			t.Errorf("%s: info=%v menu=%v", letter, m.infoOpen(), m.menuOpen())
			continue
		}
		if out := plain(m.View().Content); !strings.Contains(out, want) {
			t.Errorf("%s: the view lacks %q:\n%s", letter, want, out)
		}
		m, _ = pk(t, m, "esc")
		if m.infoOpen() || len(m.hist) != 3 {
			t.Errorf("%s: after Esc info=%v history=%d", letter, m.infoOpen(), len(m.hist))
		}
	}
}

func TestAboutShowsTheProgramsOwnAboutPage(t *testing.T) {
	m := narrow(midHistory(t), 100, 200)
	m, _ = pk(t, m, "alt+p", "a")
	out := plain(m.View().Content)
	for _, want := range []string{"cmarkbrowser", cmarkbrowser.Version, "Authors", "Doiel"} {
		if !strings.Contains(out, want) {
			t.Errorf("About lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "family_name") || strings.Contains(out, "date_released:") {
		t.Errorf("About shows the front matter as text:\n%s", out)
	}
}

func TestLicenseShowsTheWholeLicenseScrollable(t *testing.T) {
	m := narrow(midHistory(t), 80, 10)
	m, _ = pk(t, m, "alt+p", "l")
	top := plain(m.View().Content)
	if !strings.Contains(top, "GNU AFFERO GENERAL PUBLIC LICENSE") {
		t.Fatalf("not the license:\n%s", top)
	}
	m, _ = pk(t, m, "end")
	if plain(m.View().Content) == top {
		t.Error("the license did not scroll to its end")
	}
	if !strings.Contains(plain(m.View().Content), "<https://www.gnu.org/licenses/>") {
		t.Errorf("the end of the license is not reachable:\n%s", plain(m.View().Content))
	}
}

// ---- every key is in the menu or in the help ----

// TestEveryKeyTheBrowserHandlesIsInTheMenuOrTheHelp reads the source of key
// and finds each key name it compares against; a key added to the code but to
// neither the menu table nor keyHelp fails here, so the help cannot go stale.
func TestEveryKeyTheBrowserHandlesIsInTheMenuOrTheHelp(t *testing.T) {
	src, err := os.ReadFile("ui.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "ui.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	handled := map[string]bool{}
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Name.Name != "key" || fn.Recv == nil {
			continue
		}
		ast.Inspect(fn, func(n ast.Node) bool {
			be, ok := n.(*ast.BinaryExpr)
			if !ok || be.Op != token.EQL {
				return true
			}
			id, ok := be.X.(*ast.Ident)
			lit, ok2 := be.Y.(*ast.BasicLit)
			if ok && ok2 && id.Name == "s" && lit.Kind == token.STRING {
				if v, err := strconv.Unquote(lit.Value); err == nil {
					handled[v] = true
				}
			}
			return true
		})
	}
	if len(handled) < 15 {
		t.Fatalf("found only %d keys in key(): %v (the test cannot read the source)", len(handled), handled)
	}
	known := map[string]bool{}
	for _, md := range defaultMenus() {
		for _, it := range md.Items {
			if it.Key != "" {
				known[it.Key] = true
			}
			for _, s := range it.Sub {
				known[s.Key] = true
			}
		}
	}
	for _, kh := range keyHelp {
		for _, l := range kh.Literals {
			known[l] = true
		}
	}
	for k := range handled {
		if !known[k] {
			t.Errorf("key(): %q is handled but is in neither a menu nor keyHelp", k)
		}
	}
	for _, must := range []string{":", "?", "tab", "enter", "esc"} {
		if !handled[must] {
			t.Errorf("key() no longer handles %q", must)
		}
	}
}

func TestAResizeRedrawsAnOpenHelpAtTheNewWidth(t *testing.T) {
	m := narrow(midHistory(t), 100, 200)
	m, _ = pk(t, m, "?")
	m = narrow(m, 40, 200)
	if !m.infoOpen() {
		t.Fatal("a resize closed the help")
	}
	for i, l := range lines(m) {
		if n := len([]rune(l)); n > 40 {
			t.Errorf("line %d is %d wide after the resize: %q", i, n, l)
		}
	}
	if !strings.Contains(plain(m.View().Content), "Open URL") {
		t.Error("the help lost its content on resize")
	}
}
