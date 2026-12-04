package bbsync

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// State says whether BonBon runs.
type State int

// The states; Unknown is "cannot tell" (DR-0008, item 9).
const (
	NotRunning State = iota
	Running
	Unknown
)

/** Detect says whether BonBon runs on this machine. It can tell on Linux and
 * macOS; on other systems, not yet checked, the answer is Unknown.
 *
 * Returns:
 *   State — Running, NotRunning or Unknown
 *
 * Example:
 *   if bbsync.Detect() == bbsync.Running { ... }
 */
func Detect() State {
	switch runtime.GOOS {
	case "linux":
		return find("/proc")
	case "darwin":
		return findPS(ps())
	}
	return Unknown
}

// find looks for BonBon among the processes listed under proc. The packaged
// program and its helpers are named BonBon. Run from source it is electron;
// an electron that does not show it is BonBon leaves the answer open.
func find(proc string) State {
	entries, err := os.ReadDir(proc)
	if err != nil {
		return Unknown
	}
	seen, state := false, NotRunning
	for _, e := range entries {
		if _, err := strconv.Atoi(e.Name()); err != nil {
			continue
		}
		dir := filepath.Join(proc, e.Name())
		comm, err := os.ReadFile(filepath.Join(dir, "comm"))
		if err != nil {
			continue // it has ended
		}
		seen = true
		line, _ := os.ReadFile(filepath.Join(dir, "cmdline"))
		args := strings.Split(string(bytes.TrimRight(line, "\x00")), "\x00")
		name, first := strings.TrimSpace(string(comm)), filepath.Base(args[0])
		switch {
		case name == "BonBon" || first == "BonBon":
			return Running
		case name == "electron" || first == "electron":
			cwd, _ := os.Readlink(filepath.Join(dir, "cwd"))
			if strings.Contains(strings.ToLower(strings.Join(args, " ")+" "+cwd), "bonbon") {
				return Running
			}
			state = Unknown
		}
	}
	if !seen {
		return Unknown
	}
	return state
}

// findPS looks for BonBon in the program paths macOS's ps lists, one to a
// line. The packaged program is named BonBon. Run from source it is Electron,
// whose path does not say what it runs, so the answer stays open.
func findPS(list []byte, err error) State {
	if err != nil {
		return Unknown
	}
	seen, state := false, NotRunning
	for _, line := range strings.Split(string(list), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		seen = true
		switch filepath.Base(line) {
		case "BonBon":
			return Running
		case "Electron":
			state = Unknown
		}
	}
	if !seen {
		return Unknown
	}
	return state
}

// ps lists the programs running on macOS.
func ps() ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, "/bin/ps", "-axww", "-o", "comm=").Output()
}
