package docker

import (
	"bufio"
	"context"
	"errors"
	"io"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

// LogCap is how many log lines are worth keeping; older ones scroll away.
const LogCap = 5000

// Lines are handed over in batches this far apart, so that a container
// printing nonstop costs a few updates a second rather than one per line.
const logInterval = 200 * time.Millisecond

// FollowLogs streams a container's stdout and stderr, starting with its last
// tail lines, until ctx is cancelled or the container stops. It blocks, and
// passes lines to emit in order, never two batches at once. The error is nil
// when ctx was cancelled; docker's own message arrives as a line.
func (c *Client) FollowLogs(ctx context.Context, id string, tail int, emit func([]string)) error {
	id, err := arg("container", id)
	if err != nil {
		return err
	}
	if c.bin == "" {
		return errors.New("docker CLI not found")
	}
	cmd := exec.CommandContext(ctx, c.bin, "logs", "-f", "--tail", strconv.Itoa(tail), id)
	cmd.Env = c.env
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	cmd.Stderr = cmd.Stdout // one pipe, so the two stay interleaved
	if err := cmd.Start(); err != nil {
		return err
	}

	var buf lineBuffer
	flush := func() {
		if lines := buf.take(); len(lines) > 0 && ctx.Err() == nil {
			emit(lines)
		}
	}
	ended, flushed := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(flushed)
		t := time.NewTicker(logInterval)
		defer t.Stop()
		for {
			select {
			case <-t.C:
				flush()
			case <-ended:
				flush()
				return
			}
		}
	}()
	readLines(out, buf.add)
	err = cmd.Wait()
	close(ended)
	<-flushed
	if ctx.Err() != nil {
		return nil
	}
	return err
}

// readLines calls fn for every line of r. A line longer than the buffer comes
// in pieces, as one endless line must not stall the stream.
func readLines(r io.Reader, fn func(string)) {
	br := bufio.NewReaderSize(r, 64*1024)
	for {
		b, err := br.ReadSlice('\n')
		if len(b) > 0 {
			fn(strings.TrimRight(string(b), "\r\n"))
		}
		if err != nil && err != bufio.ErrBufferFull {
			return
		}
	}
}

// lineBuffer holds lines between batches, at most the newest LogCap.
type lineBuffer struct {
	mu    sync.Mutex
	lines []string
}

func (b *lineBuffer) add(s string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.lines = append(b.lines, s)
	if len(b.lines) >= 2*LogCap { // trimmed in bulk, not once per line
		b.lines = append([]string(nil), b.lines[len(b.lines)-LogCap:]...)
	}
}

func (b *lineBuffer) take() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := b.lines
	b.lines = nil
	if len(out) > LogCap {
		out = out[len(out)-LogCap:]
	}
	return out
}
