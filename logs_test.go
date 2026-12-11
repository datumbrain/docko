//go:build darwin

package main

import (
	"context"
	"sync/atomic"
	"testing"
)

func TestLogStreamKeepsOne(t *testing.T) {
	var l logStream
	var running, started atomic.Int32
	run := func(ctx context.Context) {
		started.Add(1)
		running.Add(1)
		<-ctx.Done()
		running.Add(-1)
	}
	ctx, cancel := context.WithCancel(t.Context())
	l.start(ctx, 1, run)
	l.start(ctx, 3, run) // replaces 1
	l.start(ctx, 2, run) // arrived late
	l.stop(1)            // not the current one
	l.stop(4)            // ends 3, and 4 before it starts
	l.start(ctx, 4, run)
	l.wg.Wait()
	if started.Load() != 2 || running.Load() != 0 {
		t.Fatalf("started %d, still running %d", started.Load(), running.Load())
	}
	l.start(ctx, 5, run)
	cancel() // the app quits
	l.wg.Wait()
	l.start(ctx, 6, run)
	if started.Load() != 3 || running.Load() != 0 {
		t.Fatalf("started %d, still running %d", started.Load(), running.Load())
	}
}
