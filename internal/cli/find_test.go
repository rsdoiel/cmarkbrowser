package cli

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rsdoiel/cmarkfind/corpus"
	"github.com/rsdoiel/markdownweb/toc"
)

// fill builds an index set of one page about word into a configuration's index.
func fill(t *testing.T, c corpus.Config, word string) {
	t.Helper()
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "a.md"), []byte("# Title about "+word+"\n\nText with "+word+" in it.\n"), 0o644)
	os.MkdirAll(filepath.Join(root, ".well-known"), 0o755)
	os.WriteFile(filepath.Join(root, ".well-known", "toc.opml"),
		[]byte(`<opml version="2.0"><head/><body><outline text="a" url="https://pub.example/a.md"/></body></opml>`), 0o644)
	db, err := corpus.OpenConfig(c)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.FillLocal(context.Background(), root, toc.Limits{}); err != nil {
		t.Fatal(err)
	}
}

// makeCorpus returns a new index file holding one page about word.
func makeCorpus(t *testing.T, word string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "index.db")
	fill(t, corpus.Config{IndexFile: path}, word)
	return path
}

// noConfig points the configuration directory at an empty folder.
func noConfig(t *testing.T) {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("CMARKBROWSER_DIR", "")
	t.Setenv("CMARKFIND_DIR", "")
	t.Chdir(t.TempDir())
}

// useIndex names an index file with a cmarkfind.yaml of its own, chosen by
// CMARKFIND_DIR, and returns that directory.
func useIndex(t *testing.T, path string) string {
	t.Helper()
	dir := cmarkfindDir(t, "index_file: "+path+"\nindex_dir: "+corpus.DefaultIndexDir(path)+"\n")
	t.Setenv("CMARKFIND_DIR", dir)
	return dir
}

// cmarkfindDir is a directory holding a cmarkfind.yaml.
func cmarkfindDir(t *testing.T, text string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, corpus.ConfigName), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestFindPrintsTheResultsPageAndExitsZero(t *testing.T) {
	noConfig(t)
	useIndex(t, makeCorpus(t, "badgers"))
	code, out, errs := run("find", "badgers")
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
	useIndex(t, makeCorpus(t, "badgers"))
	code, out, _ := run("find", "zebra")
	if code != 1 || !strings.Contains(out, "no matches") {
		t.Errorf("code %d out %q", code, out)
	}
}

func TestFindExitCodes(t *testing.T) {
	noConfig(t)
	notDB := filepath.Join(t.TempDir(), "x.db")
	os.WriteFile(notDB, []byte(strings.Repeat("not a database ", 500)), 0o644)
	newer := makeCorpus(t, "badgers")
	raw, _ := sql.Open("sqlite", newer)
	raw.Exec(`UPDATE meta SET value = '999' WHERE key = 'schema_version'`)
	raw.Close()
	for name, c := range map[string]struct {
		path string
		want int
	}{
		"missing index": {filepath.Join(t.TempDir(), "none.db"), 66},
		"not an index":  {notDB, 65},
		"newer schema":  {newer, 65},
	} {
		useIndex(t, c.path)
		if code, out, errs := run("find", "x"); code != c.want {
			t.Errorf("%s: exit %d, want %d\nout %q\nerr %q", name, code, c.want, out, errs)
		}
	}
}

// The index is where cmarkfind.yaml says, from each place cmarkfind looks.
func TestFindFollowsCmarkfindsConfiguration(t *testing.T) {
	noConfig(t)
	def := filepath.Dir(corpus.DefaultPath())
	os.MkdirAll(def, 0o755)
	build := func(dir, yaml, word string) {
		os.MkdirAll(dir, 0o755)
		if err := os.WriteFile(filepath.Join(dir, corpus.ConfigName), []byte(yaml), 0o644); err != nil {
			t.Fatal(err)
		}
		c, err := corpus.ReadConfig(dir)
		if err != nil {
			t.Fatal(err)
		}
		fill(t, c, word)
	}
	found := func(word string) bool { code, _, _ := run("find", word); return code == 0 }
	build(def, "", "default")
	if !found("default") {
		t.Error("the default directory")
	}
	build(".cmarkfind", "index_file: mine.db\nindex_dir: apart/indexes\n", "workspace")
	if !found("workspace") || found("default") {
		t.Error("./.cmarkfind, with an index directory that is not beside the file")
	}
	env := t.TempDir()
	build(env, "", "variable")
	t.Setenv("CMARKFIND_DIR", env)
	if !found("variable") || found("workspace") {
		t.Error("CMARKFIND_DIR")
	}
}

func TestCmarkfindsConfigurationErrorsStopTheRun(t *testing.T) {
	for name, c := range map[string]struct {
		dir  string
		want int
	}{
		"no file":  {t.TempDir(), 66},
		"bad file": {cmarkfindDir(t, "colour: red\n"), 78},
	} {
		for _, args := range [][]string{{"find", "x"}, {"open", "https://x.example/"}} {
			noConfig(t)
			t.Setenv("CMARKFIND_DIR", c.dir)
			if code, _, errs := run(args...); code != c.want || !strings.Contains(errs, c.dir) {
				t.Errorf("%s %v: exit %d (%s)", name, args, code, errs)
			}
		}
		// with the index off it is not read
		writeConfig(t, "db: off\n")
		t.Setenv("CMARKFIND_DIR", c.dir)
		if code, _, errs := run("open", "https://x.example/"); code != ExitUsage || !strings.Contains(errs, "terminal") {
			t.Errorf("%s, db off: exit %d (%s)", name, code, errs)
		}
	}
}

func TestTheDBOptionAndAFileInTheDBKeyAreGone(t *testing.T) {
	noConfig(t)
	for _, args := range [][]string{{"-db", "x.db", "find", "x"}, {"find", "-db", "off", "x"}} {
		if code, _, errs := run(args...); code != ExitUsage || !strings.Contains(errs, "cmarkfind.yaml") {
			t.Errorf("%v: exit %d (%s)", args, code, errs)
		}
	}
	writeConfig(t, "db: /data/c.db\n")
	if code, _, errs := run("find", "x"); code != ExitConfig || !strings.Contains(errs, "cmarkfind.yaml") {
		t.Errorf("db: FILE: exit %d (%s)", code, errs)
	}
}
