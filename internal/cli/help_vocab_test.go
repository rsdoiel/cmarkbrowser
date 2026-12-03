package cli

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	cmarkbrowser "github.com/rsdoiel/cmarkbrowser"
)

// The tests of cmarkfind PL-0005, slice 3: the help page and every topic page
// use the words of DR-0021 to DR-0023: index set, index file, build, Indexer.
// CHANGES.md keeps the old words as history; the help does not.

// retired matches a retired word, whole word, any case. "set" and "sets" are
// matched only when they are not part of "index set(s)".
var retired = regexp.MustCompile(`(?i)(^|[^a-z-])(fill|fills|filled|filling|forget|library|libraries|corpus|-corpus|-no-corpus|-find|-dump|-history|-no-history|-bookmarks|-style|-width|sets?)([^a-z-]|$)`)
var indexSet = regexp.MustCompile(`(?i)index\s+sets?`)

// withoutIndexSets blanks "index set(s)", even across a line break, keeping the line count.
func withoutIndexSets(text string) string {
	return indexSet.ReplaceAllStringFunc(text, func(m string) string { return strings.Repeat("\n", strings.Count(m, "\n")) })
}

// kept lists lines that may hold a retired word, each with its reason. A line
// matches when it contains the text.
var kept = []struct{ text, why string }{
	{"cmarkfind/corpus.db", "the default file name, which cmarkfind still uses"},
	{"-style NAME", "an option of the dump verb"},
	{"-style is a glamour", "an option of the dump verb"},
	{"-width N", "an option of the dump verb"},
	{"is used when set", "an environment variable"},
	{"neither set", "the VISUAL and EDITOR variables"},
	{"is set", "an environment variable"},
	{"dump -style", "an option of the dump verb"},
	{"dump -width", "an option of the dump verb"},
	{"set the defaults", "the verb set in plain English"},
	{"~/Library/Application Support", "the macOS folder, after an environment variable that is set"},
	{"set) it is read", "an environment variable"},
	{"is not set", "an environment variable"},
	{"The old corpus key", "the configuration file's error for the renamed key"},
	{"still has corpus", "the configuration file's error for the renamed key"},
}

func TestHelpAndTopicsUseNoRetiredWord(t *testing.T) {
	pages := map[string]string{"help": cmarkbrowser.FmtHelp(HelpText, "cmarkbrowser", cmarkbrowser.Version, cmarkbrowser.ReleaseDate, cmarkbrowser.ReleaseHash)}
	for _, tp := range Topics {
		pages[tp.Name] = tp.Summary + "\n" + tp.Body
	}
	var bad []string
	for name, text := range pages {
		probes := strings.Split(withoutIndexSets(text), "\n")
	lines:
		for i, line := range strings.Split(text, "\n") {
			if !retired.MatchString(probes[i]) {
				continue
			}
			for _, k := range kept {
				if strings.Contains(line, k.text) {
					continue lines
				}
			}
			bad = append(bad, fmt.Sprintf("%s:%d: %s", name, i+1, strings.TrimSpace(line)))
		}
	}
	if len(bad) > 0 {
		t.Errorf("%d lines use a retired word:\n%s", len(bad), strings.Join(bad, "\n"))
	}
}

func TestThereIsADBTopicAndNoCorpusTopic(t *testing.T) {
	var names []string
	for _, tp := range Topics {
		names = append(names, tp.Name)
	}
	got := " " + strings.Join(names, " ") + " "
	if !strings.Contains(got, " db ") || strings.Contains(got, " corpus ") {
		t.Errorf("topics:%s", got)
	}
}

// Every cmarkbrowser-NAME(7) the help names is a topic that exists.
func TestEveryManualPageReferenceNamesATopic(t *testing.T) {
	have := map[string]bool{}
	pages := map[string]string{"help": HelpText}
	for _, tp := range Topics {
		have[tp.Name] = true
		pages[tp.Name] = tp.Body
	}
	ref := regexp.MustCompile(`(?:cmarkbrowser|\{app_name\})-([a-z-]+)\(7\)`)
	for name, text := range pages {
		for _, m := range ref.FindAllStringSubmatch(text, -1) {
			if !have[m[1]] {
				t.Errorf("%s names cmarkbrowser-%s(7), which is no topic", name, m[1])
			}
		}
	}
}
