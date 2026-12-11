//go:build darwin

package main

import (
	"context"
	"sync"
	"time"

	"github.com/datumbrain/docko/internal/docker"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// Events the frontend listens for.
const (
	evStatus  = "docko:status"  // docker.Status
	evChanged = "docko:changed" // []string of kinds: container, image, volume
	evLogs    = "docko:logs"    // LogBatch
)

// watch keeps one `docker events` stream open for the life of the app and
// tells the frontend what changed, so nothing polls the engine while it runs.
// Only while the engine is down does it re-check, every few seconds, for it
// to come back.
func (a *App) watch(ctx context.Context) {
	var last *docker.Status
	for ctx.Err() == nil {
		s := a.d.Status(ctx)
		if last == nil || *last != s {
			runtime.EventsEmit(ctx, evStatus, s)
		}
		last = &s
		if !s.OK {
			sleep(ctx, 3*time.Second)
			continue
		}
		// The stream may have been down; whatever happened meanwhile is unknown.
		runtime.EventsEmit(ctx, evChanged, []string{"container", "image", "volume"})

		deb := newDebouncer(250*time.Millisecond, func(kinds []string) {
			runtime.EventsEmit(ctx, evChanged, kinds)
		})
		_ = a.d.Watch(ctx, func(e docker.Event) { deb.add(e.Type) })
		deb.stop()
		sleep(ctx, time.Second)
	}
}

func sleep(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}

// debouncer folds bursts (a compose up emits dozens of events) into one
// notification carrying the set of kinds that changed.
type debouncer struct {
	mu    sync.Mutex
	wait  time.Duration
	fire  func([]string)
	kinds map[string]bool
	timer *time.Timer
}

func newDebouncer(wait time.Duration, fire func([]string)) *debouncer {
	return &debouncer{wait: wait, fire: fire, kinds: map[string]bool{}}
}

func (d *debouncer) add(kind string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.kinds[kind] = true
	if d.timer == nil {
		d.timer = time.AfterFunc(d.wait, d.flush)
	}
}

func (d *debouncer) flush() {
	d.mu.Lock()
	kinds := make([]string, 0, len(d.kinds))
	for k := range d.kinds {
		kinds = append(kinds, k)
	}
	d.kinds = map[string]bool{}
	d.timer = nil
	d.mu.Unlock()
	if len(kinds) > 0 {
		d.fire(kinds)
	}
}

func (d *debouncer) stop() {
	d.mu.Lock()
	if d.timer != nil {
		d.timer.Stop()
		d.timer = nil
	}
	d.mu.Unlock()
}
