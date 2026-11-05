package main

import "github.com/egoist/mygo"

// buildMenu is the menu bar, the way the window can be driven without the
// mouse: a menu item's accelerator works wherever the focus is.
func (a *app) buildMenu() *mygo.Menu {
	click := func(fn func()) func(*mygo.MenuItem, *mygo.Window) {
		return func(*mygo.MenuItem, *mygo.Window) { a.do(fn) }
	}
	return mygo.NewMenu([]*mygo.MenuItem{
		{Label: T("Session"), Submenu: []*mygo.MenuItem{
			{Label: T("New connection…"), Accelerator: "CmdOrCtrl+N", Click: click(a.openForm)},
			{Label: T("Local shell"), Accelerator: "CmdOrCtrl+T", Click: click(a.openLocal)},
			{Label: T("Close"), Accelerator: "CmdOrCtrl+W", Click: click(a.closeCurrent)},
			mygo.Separator(),
			{Label: T("Edit hosts…"), Click: click(func() { a.managing = true })},
			{Label: T("Settings…"), Accelerator: "CmdOrCtrl+,", Click: click(func() { a.settingsOpen = true })},
			mygo.Separator(),
			{Role: mygo.RoleQuit, Label: T("Quit")},
		}},
		{Label: T("View"), Submenu: []*mygo.MenuItem{
			{Label: T("Language"), Submenu: []*mygo.MenuItem{
				{Label: "English", Type: mygo.MenuItemRadio, Checked: lang != "zh", Click: click(func() { a.setLang("en") })},
				{Label: "中文", Type: mygo.MenuItemRadio, Checked: lang == "zh", Click: click(func() { a.setLang("zh") })},
			}},
			{
				Label:   T("Remember passwords"),
				Type:    mygo.MenuItemCheckbox,
				Checked: a.settings.SavePasswords,
				Click:   click(func() { a.toggleRemember() }),
			},
		}},
	})
}

// applyMenu puts the menu bar in place, in the language of the moment.
func (a *app) applyMenu() {
	if a.win == nil {
		return
	}
	a.win.SetMenu(a.buildMenu())
}

// toggleRemember flips the setting the menu item shows, and the checkbox
// of the prompt with it.
func (a *app) toggleRemember() {
	a.settings.SavePasswords = !a.settings.SavePasswords
	a.remember = a.settings.SavePasswords
	a.saveSettingsNow()
	a.applyMenu()
}
