package cli

import (
	"context"
	"flag"
	"fmt"
	localpkg "github.com/rsdoiel/markdownweb/local"
	"io"
	"os"
	"runtime"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"golang.org/x/term"

	cmarkbrowser "github.com/rsdoiel/cmarkbrowser"
	"github.com/rsdoiel/cmarkbrowser/internal/browse"
	"github.com/rsdoiel/cmarkbrowser/internal/config"
	"github.com/rsdoiel/cmarkbrowser/internal/render"
	"github.com/rsdoiel/cmarkbrowser/internal/results"
	"github.com/rsdoiel/cmarkbrowser/internal/ui"
	"github.com/rsdoiel/cmarkfind/corpus"
	"github.com/rsdoiel/markdownweb/debuglog"
	"github.com/rsdoiel/markdownweb/fetch"
	"github.com/rsdoiel/markdownweb/page"
)

const appName = "cmarkbrowser"

// defaultHistory is the name of the history file when none is configured.
const defaultHistory = "history.md"

// verbs are the words that start a command; no verb means open.
var verbs = []string{"open", "dump", "find", "sync-bookmarks", "help", "version", "license"}

// removedOptions name what replaced each option the verbs and the
// configuration file took over.
var removedOptions = map[string]string{
	"dump":       "-dump is now the dump verb (cmarkbrowser dump URL|PATH)",
	"find":       "-find is now the find verb (cmarkbrowser find QUERY)",
	"corpus":     "-corpus is now -db FILE, or the db key of the configuration file",
	"no-corpus":  "-no-corpus is now -db off, or db: off in the configuration file",
	"history":    "-history is now the history key of the configuration file",
	"no-history": "-no-history is now history: off in the configuration file",
	"bookmarks":  "-bookmarks is now the bookmarks key of the configuration file",
	"style":      "-style is now the style key of the configuration file, or an option of dump",
	"width":      "-width is now the width key of the configuration file, or an option of dump",
}

// usageError turns a flag package error into a usage error, naming what
// replaced an option that no longer exists.
func usageError(err error) error {
	const marker = "flag provided but not defined: -"
	if msg := err.Error(); strings.HasPrefix(msg, marker) {
		if use, ok := removedOptions[strings.TrimPrefix(msg, marker)]; ok {
			return fmt.Errorf("%w: %s", ErrUsage, use)
		}
	}
	return fmt.Errorf("%w: %s", ErrUsage, err)
}

/** Run parses the command line and runs the program. It never calls os.Exit.
 *
 * The command line is [-db FILE|off] [-debug FILE] [VERB] [OPTIONS] [ARGUMENT],
 * where VERB is open (the default), dump, find, sync-bookmarks, help, version or
 * license. The
 * per-user choices (bookmarks, history, db, style, width) are keys of the
 * configuration file.
 *
 * Parameters:
 *   args ([]string) — the command line without the program name
 *   stdout (io.Writer) — where results and help go
 *   stderr (io.Writer) — where errors and warnings go, one line each,
 *     prefixed with the program name
 *
 * Returns:
 *   int — the exit code (0, 2 or 70 so far)
 *
 * Example:
 *   code := cli.Run([]string{"version"}, os.Stdout, os.Stderr) // 0
 */
func Run(args []string, stdout, stderr io.Writer) int {
	var showHelp, showLicense, showVersion bool
	var debugPath, dbOpt, styleOpt string
	var widthOpt int
	global := flag.NewFlagSet(appName, flag.ContinueOnError)
	global.SetOutput(io.Discard)
	global.BoolVar(&showHelp, "h", false, "show help")
	global.BoolVar(&showHelp, "help", false, "show help")
	global.BoolVar(&showLicense, "l", false, "show the license")
	global.BoolVar(&showLicense, "license", false, "show the license")
	global.BoolVar(&showVersion, "v", false, "show the version")
	global.BoolVar(&showVersion, "version", false, "show the version")
	global.StringVar(&dbOpt, "db", "", "the cmarkfind index file S, F and find use, or off")
	global.StringVar(&debugPath, "debug", "", "write a JSON-lines log of the session to this file")
	if err := global.Parse(args); err != nil {
		return fail(stderr, usageError(err))
	}
	verb, rest := "open", global.Args()
	switch {
	case showHelp:
		verb = "help"
	case showLicense:
		verb = "license"
	case showVersion:
		verb = "version"
	case len(rest) > 0 && slices.Contains(verbs, rest[0]):
		verb, rest = rest[0], rest[1:]
	}
	// The same two options are accepted after the verb; dump adds its own.
	vfs := flag.NewFlagSet(appName+" "+verb, flag.ContinueOnError)
	vfs.SetOutput(io.Discard)
	vfs.StringVar(&dbOpt, "db", dbOpt, "the cmarkfind index file, or off")
	vfs.StringVar(&debugPath, "debug", debugPath, "write a JSON-lines log of the session to this file")
	if verb == "dump" {
		vfs.StringVar(&styleOpt, "style", "", "glamour style: dark, light, notty, ascii")
		vfs.IntVar(&widthOpt, "width", 0, "columns to wrap to")
	}
	if !showHelp && !showLicense && !showVersion {
		if err := vfs.Parse(rest); err != nil {
			return fail(stderr, usageError(err))
		}
		rest = vfs.Args()
	}
	if widthOpt < 0 {
		return fail(stderr, fmt.Errorf("%w: -width %d is negative", ErrUsage, widthOpt))
	}
	switch verb {
	case "help":
		switch {
		case len(rest) > 1:
			return fail(stderr, fmt.Errorf("%w: help takes one topic (cmarkbrowser help index lists them)", ErrUsage))
		case len(rest) == 1:
			if err := helpTopic(stdout, rest[0]); err != nil {
				return fail(stderr, err)
			}
		default:
			fmt.Fprint(stdout, cmarkbrowser.FmtHelp(HelpText, appName, cmarkbrowser.Version, cmarkbrowser.ReleaseDate, cmarkbrowser.ReleaseHash))
		}
		return ExitOK
	case "license", "version":
		if len(rest) > 0 {
			return fail(stderr, fmt.Errorf("%w: %s takes no arguments", ErrUsage, verb))
		}
		if verb == "license" {
			fmt.Fprint(stdout, cmarkbrowser.LicenseText)
		} else {
			fmt.Fprintf(stdout, "%s %s %s\n", appName, cmarkbrowser.Version, cmarkbrowser.ReleaseHash)
		}
		return ExitOK
	}
	dump, findGiven := verb == "dump", verb == "find"
	find := strings.Join(rest, " ")
	switch {
	case findGiven && strings.TrimSpace(find) == "":
		return fail(stderr, fmt.Errorf("%w: find needs a query", ErrUsage))
	case dump && len(rest) != 1:
		return fail(stderr, fmt.Errorf("%w: dump needs one URL or PATH", ErrUsage))
	case verb == "sync-bookmarks" && len(rest) > 0:
		return fail(stderr, fmt.Errorf("%w: sync-bookmarks takes no arguments", ErrUsage))
	case verb == "open" && len(rest) > 1:
		return fail(stderr, fmt.Errorf("%w: at most one URL, got %d arguments", ErrUsage, len(rest)))
	}
	// The configuration is read before anything is fetched: a file that is
	// present and wrong stops the run (exit 78).
	cfg, err := config.Load()
	if err != nil {
		return fail(stderr, err)
	}
	if verb == "open" || verb == "sync-bookmarks" {
		for _, n := range config.Notes(cfg) {
			fmt.Fprintf(stderr, "%s: note: %s\n", appName, n)
		}
	}
	if verb == "sync-bookmarks" {
		return runSync(cfg, stdout, stderr)
	}
	if findGiven {
		path := dbPath(dbOpt, cfg)
		if path == "" {
			return fail(stderr, fmt.Errorf("%w: find needs an index, and the index is off (-db off or db: off)", ErrUsage))
		}
		return runFind(context.Background(), path, find, stdout, stderr)
	}
	// History is on by default; the file is where the bookmarks file is
	// (DR-0010), and the history key can say off. dump never
	// records.
	historyPath := ""
	if !dump && cfg.History != config.Off {
		historyPath = config.File(cfg.History, defaultHistory)
	}
	// With no URL the browser starts from the history file, when there is one.
	start := ""
	if len(rest) > 0 {
		start = rest[0]
	}
	fromHistory := false
	if !dump && len(rest) == 0 {
		if historyPath == "" {
			return fail(stderr, fmt.Errorf("%w: a URL is needed (try help)", ErrUsage))
		}
		if _, err := os.Stat(historyPath); err != nil {
			return fail(stderr, fmt.Errorf("%w: a URL is needed: there is no history yet in %s (try help)", ErrUsage, historyPath))
		}
		start, fromHistory = historyPath, true
	}
	if !dump && !isTerminal(stdout) {
		return fail(stderr, fmt.Errorf("%w: the browser needs a terminal; use the dump verb to print a page", ErrUsage))
	}
	style, width := cfg.Style, cfg.Width
	if styleOpt != "" {
		style = styleOpt
	}
	if widthOpt != 0 {
		width = widthOpt
	}
	if style == "" {
		style = "dark"
	}
	if width == 0 {
		width = 80
	}
	bookmarksPath := cfg.Bookmarks
	userAgent := cfg.UserAgent
	if userAgent == "" {
		userAgent = defaultUserAgent()
	}
	page.SetFetcher(fetch.New(fetch.Options{UserAgent: userAgent, Timeout: 30 * time.Second, MaxRedirects: 10}))
	// The log is created before anything is fetched, so a failure to create it
	// stops the run instead of silently losing the record the person asked for.
	var log *debuglog.Logger
	if debugPath != "" {
		f, err := os.OpenFile(debugPath, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
		if err != nil {
			return fail(stderr, fmt.Errorf("%w: %s", ErrCantCreate, err))
		}
		defer f.Close()
		log = debuglog.New(f)
		mode := "tui"
		if dump {
			mode = "dump"
		}
		log.Event("start", "schema", 1, "version", cmarkbrowser.Version, "hash", cmarkbrowser.ReleaseHash,
			"mode", mode, "user_agent", userAgent, "args", args, "goos", runtime.GOOS, "goarch", runtime.GOARCH, "pid", os.Getpid())
	}
	// A file: address is not a path, and there is no protocol for a local site
	// (DR-0001): the argument is a path, or an http:// or https:// address.
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(start)), "file:") {
		return fail(stderr, fmt.Errorf("%w: %s: give a path (./ for this folder), not a file: address", ErrUsage, start))
	}
	// An argument with no scheme is a path the person named; an address needs
	// http:// or https://. A page's own links never open files outside the site
	// root they name (page.Fetch refuses them).
	isPath := !strings.Contains(start, "://")
	var site *localpkg.Site
	if isPath && !fromHistory { // the history file is a page of its own, with no site root
		var err error
		site, start, err = localpkg.Open(start)
		if err != nil {
			code := fail(stderr, err)
			log.Event("exit", "code", code)
			return code
		}
	}
	var code int
	if dump {
		ctx := debuglog.WithContext(context.Background(), log)
		code = runDump(ctx, start, site, render.Glamour{Style: style}, width, stdout, stderr)
	} else {
		model := ui.New(start, render.Glamour{Style: style}).WithDebug(log).WithBookmarks(bookmarksPath).WithBonBon(cfg.BonBon).WithHistory(historyPath)
		if cp := dbPath(dbOpt, cfg); cp != "" {
			model = model.WithCorpus(cp, userAgent)
		}
		if isPath {
			model = model.WithLocalStart()
			if site != nil {
				model = model.WithSite(site)
			}
		}
		if _, err := tea.NewProgram(model).Run(); err != nil {
			code = fail(stderr, err)
		}
	}
	log.Event("exit", "code", code)
	return code
}

// defaultUserAgent is the User-Agent when the configuration file names none.
func defaultUserAgent() string {
	return appName + "/" + cmarkbrowser.Version
}

// runDump prints a rendered page, then its numbered links. A local file is
// read only when the person named it on the command line.
func runDump(ctx context.Context, arg string, site *localpkg.Site, r render.Renderer, width int, stdout, stderr io.Writer) int {
	var v *browse.View
	var err error
	if site != nil {
		v, err = browse.OpenLocal(ctx, arg, site, r, width)
	} else {
		v, err = browse.Open(ctx, arg, r, width)
	}
	if err != nil {
		return fail(stderr, err)
	}
	if v.Page.Reader {
		fmt.Fprintf(stderr, "%s: note: %s: an HTML page, shown in reader view\n", appName, v.Page.URL)
	}
	for _, key := range v.Missing {
		fmt.Fprintf(stderr, "cmarkbrowser: warning: %s: no front matter value for {{page.%s}}\n", v.Page.URL, key)
	}
	for _, note := range v.Notes {
		fmt.Fprintf(stderr, "cmarkbrowser: warning: %s: %s\n", v.Page.URL, note)
	}
	fmt.Fprint(stdout, v.Display(-1))
	if len(v.Links) > 0 {
		fmt.Fprintln(stdout, "\nLinks:")
		for _, l := range v.Links {
			dest := l.URL
			if l.Path != "" {
				dest = l.Path // a local page's path link is shown as the path (DR-0001)
			}
			fmt.Fprintf(stdout, "[%d] %s\n", l.N, dest)
		}
	}
	return ExitOK
}

// isTerminal reports whether w is a terminal.
func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}

// fail prints err as one line prefixed with the program name and returns its exit code.
func fail(stderr io.Writer, err error) int {
	fmt.Fprintf(stderr, "%s: %s\n", appName, err)
	return ExitCode(err)
}

/** dbPath says which index file the browser uses: the -db option, else the
 * configuration file's db key, else CMARKFIND_DB, else cmarkfind's default;
 * "" when -db off or db: off turns it off.
 *
 * Parameters:
 *   opt (string) — the -db option
 *   cfg (config.Config) — the configuration file
 *
 * Returns:
 *   string — the file, or "" for none
 *
 * Example:
 *   p := dbPath("", config.Config{}) // cmarkfind's default
 */
func dbPath(opt string, cfg config.Config) string {
	for _, v := range []string{opt, cfg.DB} {
		switch v {
		case "":
			continue
		case config.Off:
			return ""
		}
		return v
	}
	return corpus.PathFromEnv()
}

// runFind prints the results page of a corpus search (cmarkbrowser DR-0003 6):
// exit 0 with hits, 1 with none.
func runFind(ctx context.Context, path, query string, stdout, stderr io.Writer) int {
	if _, err := os.Stat(path); err != nil {
		return fail(stderr, fmt.Errorf("%w: no index at %s (cmarkfind indexer build makes one)", page.ErrNoInput, path))
	}
	db, err := corpus.Open(path)
	if err != nil {
		return fail(stderr, err)
	}
	defer db.Close()
	// a referenced index set may have files to fetch
	db.SetFetchOptions(fetch.Options{UserAgent: defaultUserAgent(), Pause: time.Second, Robots: true, StrictRobots: true})
	res, err := db.Search(ctx, strings.TrimSpace(query), 50)
	if err != nil {
		return fail(stderr, err)
	}
	fmt.Fprint(stdout, results.Page(strings.TrimSpace(query), res))
	if len(res.Hits) == 0 {
		return ExitNegative
	}
	return ExitOK
}
