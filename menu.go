//go:build darwin

package main

import (
	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/menu/keys"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// menu is the macOS menu bar. Wails' own Window menu has no Close item, so
// Cmd+W needs one of ours. It does what the red button does.
func (a *App) menu() *menu.Menu {
	window := menu.NewMenu()
	window.AddText("Minimize", keys.CmdOrCtrl("m"), func(*menu.CallbackData) { runtime.WindowMinimise(a.ctx) })
	window.AddText("Close", keys.CmdOrCtrl("w"), func(*menu.CallbackData) { runtime.Quit(a.ctx) })
	return menu.NewMenuFromItems(menu.AppMenu(), menu.EditMenu(), menu.SubMenu("Window", window))
}
