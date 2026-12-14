//go:build darwin

package main

import (
	"context"
	"sync"
	"time"

	"github.com/datumbrain/docko/internal/docker"
	"github.com/datumbrain/docko/internal/update"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App is bound to the frontend. It only forwards to internal/docker.
type App struct {
	ctx      context.Context
	quit     context.CancelFunc
	watching sync.WaitGroup
	logs     logStream
	d        *docker.Client
}

func NewApp() *App { return &App{d: docker.New()} }

func (a *App) startup(ctx context.Context) {
	a.ctx, a.quit = context.WithCancel(ctx)
	a.watching.Add(1)
	go func() {
		defer a.watching.Done()
		a.watch(a.ctx)
	}()
}

// shutdown ends the docker commands still streaming; left alone they would
// outlive the app. Wails does not cancel the startup context itself.
func (a *App) shutdown(context.Context) {
	a.quit()
	done := make(chan struct{})
	go func() {
		a.watching.Wait()
		a.logs.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
	}
}

// Version is the build version, stamped with -ldflags.
func (a *App) Version() string { return version }

// CheckUpdate returns a newer release, or nil when up to date or unreachable.
func (a *App) CheckUpdate() *update.Release { return update.Check(a.ctx, version) }

func (a *App) Status() docker.Status { return a.d.Status(a.ctx) }

func (a *App) DiskUsage() (docker.Disk, error) { return a.d.DiskUsage(a.ctx) }

func (a *App) Containers() ([]docker.Container, error) { return a.d.Containers(a.ctx) }

func (a *App) Stats() (map[string]docker.Stat, error) { return a.d.Stats(a.ctx) }

// Act runs "start", "stop", "restart" or "remove" on the given containers.
func (a *App) Act(verb string, ids []string) error { return a.d.Act(a.ctx, verb, ids) }

// FollowLogs streams a container's log as evLogs events, replacing whichever
// stream was open. stream numbers it; each must be higher than the one before.
func (a *App) FollowLogs(stream int64, id string) {
	a.logs.start(a.ctx, stream, func(ctx context.Context) {
		got := false
		err := a.d.FollowLogs(ctx, id, 500, func(lines []string) {
			got = true
			runtime.EventsEmit(a.ctx, evLogs, LogBatch{Stream: stream, Lines: lines})
		})
		if ctx.Err() != nil {
			return
		}
		end := LogBatch{Stream: stream, Lines: []string{}, End: true}
		if err != nil && !got { // otherwise the lines already say what went wrong
			end.Error = err.Error()
		}
		runtime.EventsEmit(a.ctx, evLogs, end)
	})
}

// StopLogs ends a stream started with FollowLogs.
func (a *App) StopLogs(stream int64) { a.logs.stop(stream) }

// OpenShell opens a terminal window inside a running container.
func (a *App) OpenShell(id string) error { return a.d.OpenShell(a.ctx, id) }

func (a *App) Images() ([]docker.Image, error) { return a.d.Images(a.ctx) }

func (a *App) RemoveImage(ref string) error { return a.d.RemoveImage(a.ctx, ref) }

// Reclaimable is what CleanUp would remove: dangling images and build cache.
func (a *App) Reclaimable() (docker.Reclaimable, error) { return a.d.Reclaimable(a.ctx) }

func (a *App) CleanUp() error { return a.d.CleanUp(a.ctx) }

func (a *App) Volumes() ([]docker.Volume, error) { return a.d.Volumes(a.ctx) }

// VolumeSizes can be slow; see docker.VolumeSizes.
func (a *App) VolumeSizes() (map[string]string, error) { return a.d.VolumeSizes(a.ctx) }

func (a *App) RemoveVolume(name string) error { return a.d.RemoveVolume(a.ctx, name) }

func (a *App) Run(spec docker.RunSpec) (string, error) { return a.d.Run(a.ctx, spec) }
