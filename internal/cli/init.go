package cli

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"

	"github.com/rsdoiel/cmarkbrowser/internal/config"
	"github.com/rsdoiel/cmarkbrowser/internal/safe"
)

// runInit is cmarkbrowser init [DIR] (cmarkbrowser DR-0013). With DIR it sets
// up DIR/.cmarkbrowser; without, the directory config.Dir chooses. The
// configuration file is not read: init works beside a wrong one.
func runInit(args []string, stdout, stderr io.Writer) int {
	if len(args) > 1 || (len(args) == 1 && args[0] == "") {
		return fail(stderr, fmt.Errorf("%w: init takes at most one folder", ErrUsage))
	}
	dir, from := config.Dir()
	named := len(args) == 1
	if named {
		abs, err := filepath.Abs(filepath.Join(args[0], config.LocalDirName))
		if err != nil {
			return fail(stderr, fmt.Errorf("%w: %v", ErrCantCreate, err))
		}
		dir = abs
	}
	if dir == "" {
		return fail(stderr, fmt.Errorf("%w: there is no home directory; name a folder", ErrCantCreate))
	}
	p, written, err := config.WriteStarter(dir)
	if err != nil {
		if !errors.Is(err, fs.ErrPermission) {
			err = fmt.Errorf("%w: %v", ErrCantCreate, err)
		}
		return fail(stderr, err)
	}
	if written {
		fmt.Fprintf(stdout, "wrote %s\n", safe.Line(p))
	} else {
		fmt.Fprintf(stdout, "%s is already there, left as it is\n", safe.Line(p))
	}
	if !named && from == config.FromDefault {
		return ExitOK
	}
	if filepath.Base(dir) == config.LocalDirName {
		parent := safe.Line(filepath.Dir(dir))
		fmt.Fprintf(stdout, "To use it, start %s in %s or set CMARKBROWSER_DIR=%s\n", appName, parent, safe.Line(dir))
		fmt.Fprintf(stdout, "For index sets of its own: mkdir .cmarkfind && cmarkfind init, in %s\n", parent)
	} else {
		fmt.Fprintf(stdout, "It is used while CMARKBROWSER_DIR=%s\n", safe.Line(dir))
		fmt.Fprintln(stdout, "For index sets of its own, set CMARKFIND_DIR and run cmarkfind init")
	}
	return ExitOK
}
