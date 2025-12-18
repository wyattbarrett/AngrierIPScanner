package main

import (
	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/menu/keys"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

func createAppMenu(app *App) *menu.Menu {
	appMenu := menu.NewMenu()

	// File Menu
	fileMenu := appMenu.AddSubmenu("File")
	fileMenu.AddText("Export CSV", nil, func(_ *menu.CallbackData) {
		runtime.EventsEmit(app.ctx, "menu-export-all")
	})
	fileMenu.AddText("Export Selection", nil, func(_ *menu.CallbackData) {
		runtime.EventsEmit(app.ctx, "menu-export-selection")
	})
	fileMenu.AddSeparator()
	fileMenu.AddText("Quit", keys.CmdOrCtrl("q"), func(_ *menu.CallbackData) {
		runtime.Quit(app.ctx)
	})

	// Go To Menu
	gotoMenu := appMenu.AddSubmenu("Go To")
	gotoMenu.AddText("Find", keys.CmdOrCtrl("f"), func(_ *menu.CallbackData) {
		runtime.EventsEmit(app.ctx, "menu-find")
	})
	gotoMenu.AddText("Next Alive Host", keys.CmdOrCtrl("n"), func(_ *menu.CallbackData) {
		runtime.EventsEmit(app.ctx, "menu-goto-next")
	})

	// Commands Menu
	cmdMenu := appMenu.AddSubmenu("Commands")
	cmdMenu.AddText("Open in Browser", nil, func(_ *menu.CallbackData) {
		runtime.EventsEmit(app.ctx, "menu-cmd-web")
	})
	cmdMenu.AddText("Ping", nil, func(_ *menu.CallbackData) {
		runtime.EventsEmit(app.ctx, "menu-cmd-ping")
	})
	cmdMenu.AddText("Custom...", nil, func(_ *menu.CallbackData) {
		runtime.EventsEmit(app.ctx, "menu-cmd-custom")
	})

	// Help Menu (Optional but good to keep)
	helpMenu := appMenu.AddSubmenu("Help")
	helpMenu.AddText("About", nil, func(_ *menu.CallbackData) {
		runtime.EventsEmit(app.ctx, "menu-about")
	})

	return appMenu
}
