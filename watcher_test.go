//go:build darwin

package main

import (
	"sort"
	"sync"
	"testing"
	"time"
)

func TestDebouncerFoldsBursts(t *testing.T) {
	var mu sync.Mutex
	var calls [][]string
	d := newDebouncer(30*time.Millisecond, func(k []string) {
		sort.Strings(k)
		mu.Lock()
		calls = append(calls, k)
		mu.Unlock()
	})
	for i := 0; i < 20; i++ {
		d.add("container")
	}
	d.add("image")
	time.Sleep(80 * time.Millisecond)
	d.add("volume")
	time.Sleep(80 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if len(calls) != 2 || len(calls[0]) != 2 || calls[0][0] != "container" || calls[0][1] != "image" || calls[1][0] != "volume" {
		t.Fatalf("got %v", calls)
	}
}
