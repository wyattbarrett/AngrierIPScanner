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
	fileMenu.AddText("Scan", keys.CmdOrCtrl("s"), func(_ *menu.CallbackData) {
		runtime.EventsEmit(app.ctx, "menu-scan")
	})

	// Export Submenu
	exportMenu := fileMenu.AddSubmenu("Export")
	exportMenu.AddText("Export All...", nil, func(_ *menu.CallbackData) {
		runtime.EventsEmit(app.ctx, "menu-export-all")
	})
	exportMenu.AddText("Export Selection...", nil, func(_ *menu.CallbackData) {
		runtime.EventsEmit(app.ctx, "menu-export-selection")
	})

	fileMenu.AddSeparator()
	fileMenu.AddText("Exit", keys.CmdOrCtrl("q"), func(_ *menu.CallbackData) {
		runtime.Quit(app.ctx)
	})

	// Go To Menu
	gotoMenu := appMenu.AddSubmenu("Go to")
	gotoMenu.AddText("Next alive host", keys.CmdOrCtrl("n"), func(_ *menu.CallbackData) {
		runtime.EventsEmit(app.ctx, "menu-goto-next")
	})
	gotoMenu.AddText("Previous alive host", keys.CmdOrCtrl("p"), func(_ *menu.CallbackData) {
		runtime.EventsEmit(app.ctx, "menu-goto-prev")
	})
	gotoMenu.AddSeparator()
	gotoMenu.AddText("Find...", keys.CmdOrCtrl("f"), func(_ *menu.CallbackData) {
		runtime.EventsEmit(app.ctx, "menu-find")
	})

	// Commands Menu
	cmdMenu := appMenu.AddSubmenu("Commands")
	openMenu := cmdMenu.AddSubmenu("Open")
	openMenu.AddText("Web Browser", nil, func(_ *menu.CallbackData) {
		runtime.EventsEmit(app.ctx, "menu-cmd-web")
	})
	openMenu.AddText("Windows Share", nil, func(_ *menu.CallbackData) {
		runtime.EventsEmit(app.ctx, "menu-cmd-share")
	})

	// Favorites Menu
	favMenu := appMenu.AddSubmenu("Favorites")
	favMenu.AddText("Add Current", nil, nil)

	// Tools Menu
	toolsMenu := appMenu.AddSubmenu("Tools")
	// ... (rest preserved)
	toolsMenu.AddText("Preferences", keys.CmdOrCtrl("p"), nil)
	toolsMenu.AddText("Fetchers", keys.CmdOrCtrl("o"), nil)
	toolsMenu.AddSeparator()

	selectionMenu := toolsMenu.AddSubmenu("Selection")
	selectionMenu.AddText("Alive hosts", nil, func(_ *menu.CallbackData) {
		runtime.EventsEmit(app.ctx, "menu-select-alive")
	})
	selectionMenu.AddText("Dead hosts", nil, func(_ *menu.CallbackData) {
		runtime.EventsEmit(app.ctx, "menu-select-dead")
	})
	selectionMenu.AddSeparator()
	selectionMenu.AddText("Invert selection", keys.CmdOrCtrl("i"), func(_ *menu.CallbackData) {
		runtime.EventsEmit(app.ctx, "menu-select-invert")
	})

	toolsMenu.AddText("Scan statistics", keys.CmdOrCtrl("t"), nil)

	// Help Menu
	helpMenu := appMenu.AddSubmenu("Help")
	helpMenu.AddText("About", nil, func(_ *menu.CallbackData) {
		runtime.EventsEmit(app.ctx, "menu-about")
	})

	return appMenu
}
