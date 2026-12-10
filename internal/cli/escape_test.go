package cli

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode"

	"github.com/rsdoiel/cmarkbrowser/internal/bbsync"
)

// A page must not be able to send the terminal anything but its text: no escape
// sequence, whether written raw or as a character reference, and no
// bidirectional override. Colours and hyperlinks are the renderer's own.

var (
	ownStyle = regexp.MustCompile(`\x1b\[[0-9;:]*m`)
	ownLink  = regexp.MustCompile(`\x1b\]8;[^\x00-\x1f\x7f]*(\x07|\x1b\\)`)
)

func safeOutput(t *testing.T, what, out string) {
	t.Helper()
	if strings.Contains(out, "\x1b[5m") {
		t.Errorf("%s: the page's blink reached the terminal: %q", what, out)
	}
	for _, r := range ownLink.ReplaceAllString(ownStyle.ReplaceAllString(out, ""), "") {
		if r != '\n' && r != '\t' && (unicode.IsControl(r) || r >= 0x202a && r <= 0x202e || r >= 0x2066 && r <= 0x2069) {
			t.Errorf("%s: %U reached the terminal: %q", what, r, out)
			return
		}
	}
}

const hostile = "---\ntitle: \"T\\e]0;owned\\a\"\nnote: \"\\e[5mmeta\"\n---\n# Head &#27;[5mblink\n\n" +
	"raw \x1b[5mblink \x1b]0;owned\x07 \x1b[2J bidi \u202eevil &#x202e;more &#155;5m c1 \u009b5m\r\n\n" +
	"ref &#27;]0;owned&#7; short &#27[5mx `code &#27;[5m` {{page.note}}\n\n" +
	"| a |\n|---|\n| &#27;[5mcell |\n\n- &#x1b;[5mitem\n\n[a &#27;[5mlink](b.md) ![&#27;[5malt](i.png)\n\n```\nfenced \x1b[5m\n```\n"

func TestDumpSendsNoEscapeFromAPage(t *testing.T) {
	configHome(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/markdown")
		w.Write([]byte(hostile))
	}))
	t.Cleanup(srv.Close)
	file := filepath.Join(t.TempDir(), "a.md")
	os.WriteFile(file, []byte(hostile), 0o644)
	for _, style := range []string{"notty", "dark"} {
		for _, addr := range []string{srv.URL + "/p.md", file} {
			code, out, errs := run("dump", "-style", style, addr)
			if code != 0 {
				t.Fatalf("code %d %q", code, errs)
			}
			safeOutput(t, style+" stdout", out)
			safeOutput(t, style+" stderr", errs)
			for _, want := range []string{"Head", "blink", "evil", "cell", "item", "fenced"} {
				if !strings.Contains(ownStyle.ReplaceAllString(out, ""), want) {
					t.Errorf("%s: the text %q is lost:\n%q", style, want, out)
				}
			}
		}
	}
}

func TestAnErrorNamingHostileTextSendsNoEscape(t *testing.T) {
	configHome(t)
	_, _, errs := run("dump", filepath.Join(t.TempDir(), "no\x1b[5m\u202esuch.md"))
	safeOutput(t, "stderr", errs)
}

func TestFindSendsNoEscapeFromAnIndexedPage(t *testing.T) {
	noConfig(t)
	useIndex(t, makeCorpus(t, "badgers \x1b[5m \x1b]0;x\x07 \u202e"))
	code, out, errs := run("find", "badgers")
	if code != 0 {
		t.Fatalf("code %d %q", code, errs)
	}
	safeOutput(t, "find", out)
}

func TestTheSyncPreviewSendsNoEscapeFromBonBonsFile(t *testing.T) {
	_, bb := syncHome(t, "n\n", bbsync.NotRunning)
	os.WriteFile(bb, []byte(strings.Replace(syncBB, `text="`, "text=\"&#x9b;5m&#x202e;", -1)), 0o600)
	_, out, errs := run("sync-bookmarks")
	safeOutput(t, "preview", out)
	safeOutput(t, "stderr", errs)
}
