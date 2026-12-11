package docker

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// fakeDocker is a Client whose docker is a shell script.
func fakeDocker(t *testing.T, script string) *Client {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "docker")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"+script), 0o700); err != nil {
		t.Fatal(err)
	}
	return &Client{bin: bin, env: os.Environ()}
}

func TestFollowLogsDeliversEveryLine(t *testing.T) {
	c := fakeDocker(t, `echo "$@"; i=1; while [ $i -le 3000 ]; do echo $i; i=$((i+1)); done; echo err >&2; printf 'no newline'`)
	var got []string
	if err := c.FollowLogs(t.Context(), "web", 500, func(l []string) { got = append(got, l...) }); err != nil {
		t.Fatal(err)
	}
	want := []string{"logs -f --tail 500 web"}
	for i := 1; i <= 3000; i++ {
		want = append(want, strconv.Itoa(i))
	}
	want = append(want, "err", "no newline")
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %d lines, want %d", len(got), len(want))
	}
}

func TestFollowLogsCancelKillsDocker(t *testing.T) {
	c := fakeDocker(t, "echo $$; exec sleep 60")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	pids := make(chan string, 1)
	done := make(chan error, 1)
	go func() {
		done <- c.FollowLogs(ctx, "web", 1, func(l []string) { pids <- l[0] })
	}()
	var pid int
	select {
	case s := <-pids:
		pid, _ = strconv.Atoi(s)
	case <-time.After(5 * time.Second):
		t.Fatal("no output: a quiet container's lines must not wait for it to end")
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("cancelling is not an error, got %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("did not stop")
	}
	if err := syscall.Kill(pid, 0); err != syscall.ESRCH {
		t.Errorf("docker logs is still running: %v", err)
	}
}

func TestFollowLogsErrors(t *testing.T) {
	c := fakeDocker(t, "echo no such container >&2; exit 1")
	var got []string
	err := c.FollowLogs(t.Context(), "gone", 1, func(l []string) { got = append(got, l...) })
	if err == nil || len(got) != 1 || got[0] != "no such container" {
		t.Errorf("got %q, %v", got, err)
	}
	if err := c.FollowLogs(t.Context(), "--details", 1, nil); err == nil {
		t.Error("flag-like id accepted")
	}
}

func TestReadLines(t *testing.T) {
	long := strings.Repeat("x", 100*1024)
	var got []string
	readLines(strings.NewReader("a\r\n\n"+long+"\nz"), func(s string) { got = append(got, s) })
	if len(got) != 5 || got[0] != "a" || got[1] != "" || got[2]+got[3] != long || got[4] != "z" {
		t.Fatalf("got %d lines", len(got))
	}
}

func TestLineBufferKeepsNewest(t *testing.T) {
	var b lineBuffer
	n := 3*LogCap + 7
	for i := range n {
		b.add(fmt.Sprint(i))
	}
	got := b.take()
	if len(got) != LogCap || got[0] != fmt.Sprint(n-LogCap) || got[LogCap-1] != fmt.Sprint(n-1) {
		t.Fatalf("got %d lines", len(got))
	}
	if b.take() != nil {
		t.Error("take should empty the buffer")
	}
}
