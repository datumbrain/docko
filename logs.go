//go:build darwin

package main

import (
	"context"
	"sync"
)

// LogBatch is the payload of evLogs.
type LogBatch struct {
	Stream int64    `json:"stream"`
	Lines  []string `json:"lines"`
	End    bool     `json:"end"` // the last batch: the container stopped, or Error says why
	Error  string   `json:"error"`
}

// logStream keeps at most one log stream running. The frontend numbers its
// streams upwards, because its calls are not guaranteed to arrive in order: a
// stream that was already stopped or replaced must not start late.
type logStream struct {
	mu     sync.Mutex
	last   int64
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

// start replaces the running stream with run, unless n is out of date.
func (l *logStream) start(ctx context.Context, n int64, run func(context.Context)) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if n <= l.last || ctx.Err() != nil {
		return
	}
	l.last = n
	if l.cancel != nil {
		l.cancel()
	}
	ctx, cancel := context.WithCancel(ctx)
	l.cancel = cancel
	l.wg.Add(1)
	go func() {
		defer l.wg.Done()
		defer cancel()
		run(ctx)
	}()
}

// stop ends stream n, or keeps it from starting if it has not yet.
func (l *logStream) stop(n int64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if n < l.last {
		return
	}
	l.last = n
	if l.cancel != nil {
		l.cancel()
		l.cancel = nil
	}
}
