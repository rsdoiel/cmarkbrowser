// Package cli is the cmarkbrowser command line: option parsing, help and the
// exit codes of workspace DR-0003.
package cli

import (
	"errors"
	"io/fs"

	"github.com/rsdoiel/cmarkbrowser/internal/bbsync"
	"github.com/rsdoiel/cmarkbrowser/internal/bookmarks"
	"github.com/rsdoiel/cmarkbrowser/internal/config"
	"github.com/rsdoiel/cmarkfind/corpus"
	"github.com/rsdoiel/markdownweb/page"
)

// Exit codes, per workspace DR-0003. Only the classes this program can
// produce so far are listed; add the others when something returns them.
const (
	ExitOK           = 0
	ExitNegative     = 1
	ExitUsage        = 2
	ExitData         = 65
	ExitNoInput      = 66
	ExitUnavailable  = 69
	ExitInternal     = 70
	ExitCantCreate   = 73
	ExitIO           = 74
	ExitTempFail     = 75
	ExitNoPermission = 77
	ExitConfig       = 78
)

// ErrUsage marks a bad command line; wrap it with %w to exit 2.
var ErrUsage = errors.New("usage")

// ErrCantCreate marks output that cannot be created (a debug log file); wrap
// it with %w to exit 73.
var ErrCantCreate = errors.New("cannot create")

/** ExitCode is the one place an error becomes an exit code. It classifies by
 * sentinel with errors.Is, never by message text.
 *
 * Parameters:
 *   err (error) — nil, or an error wrapping one of this package's sentinels
 *
 * Returns:
 *   int — 0 for nil, the class code (2, 65, 66, 69, 73, 74, 75, 77, 78), or ExitInternal for an unclassified error
 *
 * Example:
 *   cli.ExitCode(fmt.Errorf("%w: no URL", cli.ErrUsage)) // 2
 */
func ExitCode(err error) int {
	switch {
	case err == nil:
		return ExitOK
	case errors.Is(err, ErrUsage):
		return ExitUsage
	case errors.Is(err, bookmarks.ErrFormat):
		return ExitUsage
	case errors.Is(err, bbsync.ErrWrite):
		return ExitIO
	case errors.Is(err, fs.ErrPermission):
		return ExitNoPermission
	case errors.Is(err, ErrCantCreate):
		return ExitCantCreate
	case errors.Is(err, config.ErrConfig), errors.Is(err, corpus.ErrConfig):
		return ExitConfig
	case errors.Is(err, page.ErrData), errors.Is(err, corpus.ErrSchema),
		errors.Is(err, bbsync.ErrData), errors.Is(err, bookmarks.ErrOutline), errors.Is(err, bookmarks.ErrEdit),
		errors.Is(err, bookmarks.ErrNotText), errors.Is(err, bookmarks.ErrImportOPML):
		return ExitData
	case errors.Is(err, corpus.ErrLocked), errors.Is(err, bbsync.ErrChanged), errors.Is(err, bbsync.ErrRunning):
		return ExitTempFail
	case errors.Is(err, page.ErrNoInput), errors.Is(err, bbsync.ErrMissing), errors.Is(err, corpus.ErrNoConfig):
		return ExitNoInput
	case errors.Is(err, page.ErrUnavailable):
		return ExitUnavailable
	}
	return ExitInternal
}
