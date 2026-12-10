package cli

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"golang.org/x/term"

	"github.com/rsdoiel/cmarkbrowser/internal/bbsync"
	"github.com/rsdoiel/cmarkbrowser/internal/config"
	"github.com/rsdoiel/cmarkbrowser/internal/safe"
)

// What a sync asks of the machine; tests replace them.
var (
	stdin       io.Reader = os.Stdin
	interactive           = func(stdout io.Writer) bool { return isTerminal(stdout) && isInput(os.Stdin) }
	bonbonState           = bbsync.Detect
)

// isInput reports whether f is a terminal a person can answer at.
func isInput(f *os.File) bool { return term.IsTerminal(int(f.Fd())) }

// runSync is the sync-bookmarks verb (DR-0008, items 6, 7, 9 and 12): the
// preview, the questions, and the writing. With no terminal it only prints.
func runSync(cfg config.Config, stdout, stderr io.Writer) int {
	pair, err := bbsync.PairFor(cfg)
	if err != nil {
		return fail(stderr, err)
	}
	s, err := bbsync.Open(pair)
	if err != nil {
		return fail(stderr, err)
	}
	now := time.Now()
	plan, err := s.Compare(now, false)
	if err != nil {
		return fail(stderr, err)
	}
	asking := plan.Overwritten && len(plan.Changes) > 0
	if asking {
		fmt.Fprint(stdout, safe.Text(s.SavedOver()))
	} else {
		fmt.Fprint(stdout, safe.Text(s.Preview(plan)))
	}
	if len(plan.Changes) == 0 {
		// What both hold is remembered, so that a later removal is a deletion.
		if interactive(stdout) {
			if err := s.Write(plan, now, bonbonState); err != nil {
				return fail(stderr, err)
			}
		}
		fmt.Fprintln(stdout, "\nNothing to do.")
		return ExitOK
	}
	if !interactive(stdout) {
		fmt.Fprintln(stdout, "\nThere is no terminal to ask at, so nothing was changed.")
		return ExitOK
	}
	in := bufio.NewReader(stdin)
	ask := func(question string) string {
		fmt.Fprintf(stdout, "\n%s ", question)
		line, _ := in.ReadString('\n') // no answer is no
		return strings.ToLower(strings.TrimSpace(line))
	}
	declined := func() int {
		fmt.Fprintln(stdout, "Nothing was changed.")
		return ExitOK
	}
	if asking {
		switch ask("Restore what is gone (r), delete it from the bookmarks file too (d), or cancel? [r/d/C]") {
		case "r", "restore":
			if plan, err = s.Compare(now, true); err != nil {
				return fail(stderr, err)
			}
		case "d", "delete":
		default:
			return declined()
		}
		fmt.Fprintf(stdout, "\n%s", safe.Text(s.Preview(plan)))
	}
	question := "Apply these changes? [y/N]"
	if _, bonbon := s.Changed(plan); bonbon {
		switch bonbonState() {
		case bbsync.Running:
			return fail(stderr, bbsync.ErrRunning)
		case bbsync.Unknown:
			question = "Is BonBon closed? Apply these changes? [y/N]"
		}
	}
	if a := ask(question); a != "y" && a != "yes" {
		return declined()
	}
	if err := s.Write(plan, time.Now(), bonbonState); err != nil {
		return fail(stderr, err)
	}
	fmt.Fprintln(stdout, "Done.")
	return ExitOK
}
