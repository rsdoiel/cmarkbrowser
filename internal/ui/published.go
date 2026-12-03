package ui

import (
	"context"
	"io/fs"
	"sync"
	"time"

	"github.com/rsdoiel/cmarkbrowser"
	"github.com/rsdoiel/cmarkfind/index"
	"github.com/rsdoiel/cmarkfind/remote"
	"github.com/rsdoiel/markdownweb/fetch"
)

// A published index is read through one client for the whole of the browser's
// run: one request to a site at a time, at least indexPause apart, longer when
// its robots.txt asks (cmarkfind DR-0026). Each search or change of the index
// sets is a run of it, so what stops one does not stop the next (cmarkfind
// DR-0029).

// indexPause is the least wait between requests for a published index.
const indexPause = time.Second

// indexSleep replaces the wait in tests; nil waits for real.
var indexSleep func(time.Duration)

// publishedOptions are the fetcher's options for a published index.
func publishedOptions() fetch.Options {
	return fetch.Options{UserAgent: "cmarkbrowser/" + cmarkbrowser.Version, Pause: indexPause, Robots: true, StrictRobots: true, Sleep: indexSleep}
}

func newPublished() *remote.Client { return remote.NewClient(publishedOptions()) }

// keptIndex is a published index opened once for the browser's run, so that
// what it has read is not asked for again. Each search that uses it gives it
// that search's context and run to read the rest with.
type keptIndex struct {
	turn sync.Mutex // held by the one search that is using the index
	src  fs.FS      // what that search reads with
	ix   *index.Index
}

// Open is index.Source.
func (k *keptIndex) Open(name string) (fs.File, error) { return k.src.Open(name) }

// use gives the index to one search; done ends its turn and must be called,
// also after an error.
func (k *keptIndex) use(ctx context.Context, run *remote.Client, manifest string) (_ *index.Index, done func(), _ error) {
	k.turn.Lock()
	done = k.turn.Unlock
	src, err := run.NewSource(ctx, manifest)
	if err != nil {
		return nil, done, err
	}
	k.src = src
	if k.ix == nil {
		ix, err := index.OpenSource(k)
		if err != nil {
			return nil, done, err
		}
		k.ix = ix
	}
	return k.ix, done, nil
}
