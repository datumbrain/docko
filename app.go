//go:build darwin

package main

import (
	"context"

	"github.com/datumbrain/docko/internal/docker"
	"github.com/datumbrain/docko/internal/update"
)

// App is bound to the frontend. It only forwards to internal/docker.
type App struct {
	ctx context.Context
	d   *docker.Client
}

func NewApp() *App { return &App{d: docker.New()} }

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	go a.watch(ctx)
}

// Version is the build version, stamped with -ldflags.
func (a *App) Version() string { return version }

// CheckUpdate returns a newer release, or nil when up to date or unreachable.
func (a *App) CheckUpdate() *update.Release { return update.Check(a.ctx, version) }

func (a *App) Status() docker.Status { return a.d.Status(a.ctx) }

func (a *App) Containers() ([]docker.Container, error) { return a.d.Containers(a.ctx) }

func (a *App) Stats() (map[string]docker.Stat, error) { return a.d.Stats(a.ctx) }

// Act runs "start", "stop", "restart" or "remove" on the given containers.
func (a *App) Act(verb string, ids []string) error { return a.d.Act(a.ctx, verb, ids) }

func (a *App) Logs(id string, lines int) (string, error) { return a.d.Logs(a.ctx, id, lines) }

func (a *App) Images() ([]docker.Image, error) { return a.d.Images(a.ctx) }

func (a *App) RemoveImage(ref string) error { return a.d.RemoveImage(a.ctx, ref) }

func (a *App) Volumes() ([]docker.Volume, error) { return a.d.Volumes(a.ctx) }

func (a *App) RemoveVolume(name string) error { return a.d.RemoveVolume(a.ctx, name) }

func (a *App) Run(spec docker.RunSpec) (string, error) { return a.d.Run(a.ctx, spec) }
