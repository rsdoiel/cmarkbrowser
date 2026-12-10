package cli

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rsdoiel/cmarkbrowser/internal/config"
	"github.com/rsdoiel/cmarkfind/corpus"
	"github.com/rsdoiel/markdownweb/toc"
)

// makeCorpus fills a corpus from a tiny local site whose pages mention word.
func makeCorpus(t *testing.T, word string) string {
	t.Helper()
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "a.md"), []byte("# Title about "+word+"\n\nText with "+word+" in it.\n"), 0o644)
	os.MkdirAll(filepath.Join(root, ".well-known"), 0o755)
	os.WriteFile(filepath.Join(root, ".well-known", "toc.opml"),
		[]byte(`<opml version="2.0"><head/><body><outline text="a" url="https://pub.example/a.md"/></body></opml>`), 0o644)
	path := filepath.Join(t.TempDir(), "corpus.db")
	db, err := corpus.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.FillLocal(context.Background(), root, toc.Limits{}); err != nil {
		t.Fatal(err)
	}
	return path
}

// noConfig points the configuration directory at an empty folder.
func noConfig(t *testing.T) {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("CMARKBROWSER_DIR", "")
	t.Setenv("CMARKFIND_DB", "")
}

func TestFindPrintsTheResultsPageAndExitsZero(t *testing.T) {
	noConfig(t)
	db := makeCorpus(t, "badgers")
	code, out, errs := run("-db", db, "find", "badgers")
	if code != 0 || errs != "" {
		t.Fatalf("code %d err %q", code, errs)
	}
	for _, want := range []string{"# Search: badgers", "1 hit, searched 1 page", "[Title about badgers](https://pub.example/a.md)"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
}

func TestFindWithNoMatchExitsOneAndStillPrintsThePage(t *testing.T) {
	noConfig(t)
	code, out, _ := run("-db", makeCorpus(t, "badgers"), "find", "zebra")
	if code != 1 || !strings.Contains(out, "no matches") {
		t.Errorf("code %d out %q", code, out)
	}
}

func TestFindExitCodes(t *testing.T) {
	noConfig(t)
	good := makeCorpus(t, "badgers")
	notDB := filepath.Join(t.TempDir(), "x.db")
	os.WriteFile(notDB, []byte(strings.Repeat("not a database ", 500)), 0o644)
	newer := makeCorpus(t, "badgers")
	raw, _ := sql.Open("sqlite", newer)
	raw.Exec(`UPDATE meta SET value = '999' WHERE key = 'schema_version'`)
	raw.Close()
	cases := []struct {
		name string
		args []string
		want int
	}{
		{"missing corpus", []string{"-db", filepath.Join(t.TempDir(), "none.db"), "find", "x"}, 66},
		{"not a corpus", []string{"-db", notDB, "find", "x"}, 65},
		{"newer schema", []string{"-db", newer, "find", "x"}, 65},
		{"with -db off", []string{"-db", "off", "find", "x"}, 2},
		{"empty query", []string{"-db", good, "find", " "}, 2},
	}
	for _, c := range cases {
		if code, out, errs := run(c.args...); code != c.want {
			t.Errorf("%s: exit %d, want %d\nout %q\nerr %q", c.name, code, c.want, out, errs)
		}
	}
}

func TestDBPathFallsBackToCmarkfindsDefault(t *testing.T) {
	t.Setenv("CMARKFIND_DB", "")
	if got := dbPath("", config.Config{}); got != corpus.DefaultPath() {
		t.Errorf("got %q", got)
	}
}
