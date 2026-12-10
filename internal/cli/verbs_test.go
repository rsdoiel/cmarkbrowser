package cli

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	cmarkbrowser "github.com/rsdoiel/cmarkbrowser"
)

// writeConfig writes cmarkbrowser.yaml in a fresh configuration directory.
func writeConfig(t *testing.T, text string) string {
	t.Helper()
	p := configHome(t)
	t.Setenv("CMARKFIND_DIR", "")
	os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func pageSite(t *testing.T, body string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/markdown")
		w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestDumpVerbPrintsTheRenderedPageWithItsOptionsAfterTheVerb(t *testing.T) {
	configHome(t)
	srv := pageSite(t, "# Heading\n\nSee [x](y.md)\n")
	code, out, errs := run("dump", "-style", "notty", "-width", "40", srv.URL+"/p.md")
	if code != 0 || errs != "" || !strings.Contains(out, "Heading") || !strings.Contains(out, "[1] "+srv.URL+"/y.md") {
		t.Errorf("code %d, stdout %q, stderr %q", code, out, errs)
	}
}

func TestTheOldModeAndSettingFlagsNameTheirReplacement(t *testing.T) {
	configHome(t)
	cases := map[string]string{
		"-dump":       "dump",
		"-find":       "find",
		"-corpus":     "db",
		"-db":         "cmarkfind.yaml",
		"-no-corpus":  "db",
		"-history":    "history",
		"-no-history": "history",
		"-bookmarks":  "bookmarks",
		"-style":      "style",
		"-width":      "width",
	}
	for flag, word := range cases {
		code, out, errs := run(flag, "x")
		if code != ExitUsage || out != "" || !strings.Contains(errs, flag) || !strings.Contains(errs, word) || strings.Count(errs, "\n") != 1 {
			t.Errorf("%s: code %d, stdout %q, stderr %q", flag, code, out, errs)
		}
	}
}

func TestDumpOnlyKnowsStyleAndWidthAndNeedsOneURL(t *testing.T) {
	configHome(t)
	if code, _, _ := run("dump"); code != ExitUsage {
		t.Errorf("dump with no URL: exit %d", code)
	}
	if code, _, _ := run("dump", "https://a.example/", "https://b.example/"); code != ExitUsage {
		t.Errorf("dump with two URLs: exit %d", code)
	}
	if code, _, _ := run("dump", "-bookmarks", "b.md", "https://a.example/"); code != ExitUsage {
		t.Errorf("dump -bookmarks: exit %d", code)
	}
}

func TestOpenVerbIsTheDefaultAndNeedsATerminal(t *testing.T) {
	configHome(t)
	for _, args := range [][]string{{"open", "https://x.example/"}, {"https://x.example/"}} {
		if code, _, errs := run(args...); code != ExitUsage || !strings.Contains(errs, "terminal") || !strings.Contains(errs, "dump") {
			t.Errorf("%v: exit %d (%s)", args, code, errs)
		}
	}
	if code, _, _ := run("open", "https://a.example/", "https://b.example/"); code != ExitUsage {
		t.Errorf("two URLs: exit %d", code)
	}
}

func TestHelpVersionAndLicenseVerbs(t *testing.T) {
	configHome(t)
	code, out, _ := run("help")
	if code != 0 || strings.Contains(out, "{app_name}") || !strings.Contains(out, "dump") {
		t.Errorf("help: %d %q", code, out)
	}
	if code, out, _ := run("help", "index"); code != 0 || !strings.Contains(out, "search") {
		t.Errorf("help index: %d %q", code, out)
	}
	if code, _, _ := run("help", "nope"); code != ExitUsage {
		t.Errorf("help nope: %d", code)
	}
	if code, out, _ := run("version"); code != 0 || !strings.Contains(out, cmarkbrowser.Version) {
		t.Errorf("version: %d %q", code, out)
	}
	if code, out, _ := run("license"); code != 0 || out != cmarkbrowser.LicenseText {
		t.Errorf("license: %d", code)
	}
	for _, verb := range []string{"version", "license"} {
		if code, _, _ := run(verb, "extra"); code != ExitUsage {
			t.Errorf("%s extra: exit %d", verb, code)
		}
	}
}

func TestTheWordsAfterFindAreOneQuery(t *testing.T) {
	noConfig(t)
	useIndex(t, makeCorpus(t, "badgers"))
	if code, out, errs := run("find", "title", "about"); code != 0 || errs != "" || !strings.Contains(out, "# Search: title about") {
		t.Errorf("%d %q %q", code, out, errs)
	}
}

func TestFindUsageErrors(t *testing.T) {
	noConfig(t)
	useIndex(t, makeCorpus(t, "badgers"))
	for name, args := range map[string][]string{
		"no query":      {"find"},
		"blank query":   {"find", " "},
		"dump's option": {"find", "-style", "dark", "x"},
	} {
		if code, _, errs := run(args...); code != ExitUsage {
			t.Errorf("%s: exit %d (%s)", name, code, errs)
		}
	}
}

func TestDBOffInTheFileTurnsSearchOff(t *testing.T) {
	writeConfig(t, "db: off\n")
	if code, _, errs := run("find", "badgers"); code != ExitUsage || !strings.Contains(errs, "off") {
		t.Errorf("exit %d (%s)", code, errs)
	}
}

func TestHistoryKeyOffMeansNoHistoryAndNoStartPage(t *testing.T) {
	writeConfig(t, "history: off\n")
	t.Chdir(t.TempDir())
	os.WriteFile("history.md", []byte("# History\n"), 0o644)
	if code, _, errs := run(); code != ExitUsage || !strings.Contains(errs, "a URL is needed") || strings.Contains(errs, "terminal") {
		t.Errorf("exit %d (%s)", code, errs)
	}
}

func TestHistoryKeyNamesTheStartPage(t *testing.T) {
	hist := filepath.Join(t.TempDir(), "mine.md")
	os.WriteFile(hist, []byte("# History\n\n- [A](https://x.org/a) (2026-11-20 14:03)\n"), 0o644)
	writeConfig(t, "history: "+hist+"\n")
	t.Chdir(t.TempDir())
	for _, args := range [][]string{{}, {"open"}} {
		if code, _, errs := run(args...); code != ExitUsage || !strings.Contains(errs, "terminal") {
			t.Errorf("%v: exit %d (%s)", args, code, errs)
		}
	}
}

func TestNoHistoryYetNamesTheFile(t *testing.T) {
	writeConfig(t, "")
	t.Chdir(t.TempDir())
	if code, _, errs := run("open"); code != ExitUsage || !strings.Contains(errs, "no history yet in ") || !strings.Contains(errs, "history.md") {
		t.Errorf("exit %d (%s)", code, errs)
	}
}

func TestStyleAndWidthKeysAreTheDumpDefaultsAndTheOptionsOverrideThem(t *testing.T) {
	writeConfig(t, "style: notty\nwidth: 24\n")
	words := strings.Repeat("alpha beta gamma delta ", 8)
	srv := pageSite(t, words+"\n")
	longest := func(args ...string) int {
		code, out, errs := run(append(args, srv.URL+"/p.md")...)
		if code != 0 {
			t.Fatalf("code %d (%s)", code, errs)
		}
		n := 0
		for _, line := range strings.Split(strings.SplitN(out, "\nLinks:", 2)[0], "\n") {
			n = max(n, len([]rune(strings.TrimRight(line, " "))))
		}
		return n
	}
	if n := longest("dump"); n > 24 {
		t.Errorf("width key: longest line %d", n)
	}
	if n := longest("dump", "-width", "60"); n <= 24 || n > 60 {
		t.Errorf("-width: longest line %d", n)
	}
}

func TestDebugOptionAfterTheVerb(t *testing.T) {
	configHome(t)
	srv := pageSite(t, "# Hi\n")
	logPath := filepath.Join(t.TempDir(), "d.jsonl")
	if code, _, errs := run("dump", "-style", "notty", "-debug", logPath, srv.URL+"/p.md"); code != 0 {
		t.Fatalf("code %d (%s)", code, errs)
	}
	if b, _ := os.ReadFile(logPath); !strings.Contains(string(b), `"mode":"dump"`) {
		t.Errorf("log %s", b)
	}
}
