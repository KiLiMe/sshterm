// menu.go is the menus of the title band: File, View and Help, drawn in
// the window as the rest of the interface is.
package main

import "github.com/egoist/mygo/ui"

// menus draws the band's menus, at its left, in the order of a menu bar.
func (a *app) menus(c *ui.Context) {
	a.menuButton(c, T("File"), func(m *ui.Menu) {
		if m.Item(T("New connection…")).Chosen() {
			a.do(a.openForm)
		}
		if m.Item(T("Local shell")).Chosen() {
			a.do(a.openLocal)
		}
		m.Separator()
		if m.Item(T("Close tab")).Disabled(a.active() == nil).Chosen() {
			a.do(a.closeCurrent)
		}
		if m.Item(T("Close all tabs")).Disabled(len(a.all()) == 0).Chosen() {
			a.do(a.closeAll)
		}
		m.Separator()
		if m.Item(T("Edit hosts…")).Chosen() {
			a.do(func() { a.managing = true })
		}
		if m.Item(T("Settings…")).Chosen() {
			a.do(func() { a.settingsOpen = true })
		}
		m.Separator()
		if m.Item(T("Quit")).Chosen() {
			a.do(func() { a.win.Close() })
		}
	})
	a.menuButton(c, T("View"), func(m *ui.Menu) {
		if m.Item(T("Saved connections")).Checked(a.panelOpen && a.panelView == viewHosts).Chosen() {
			a.do(func() { a.panelOpen, a.panelView = true, viewHosts })
		}
		if m.Item(T("Sessions")).Checked(a.panelOpen && a.panelView == viewSessions).Chosen() {
			a.do(func() { a.panelOpen, a.panelView = true, viewSessions })
		}
		m.Separator()
		if m.Item(T("Split down")).Chosen() {
			a.do(func() { a.split(false) })
		}
		if m.Item(T("Split right")).Chosen() {
			a.do(func() { a.split(true) })
		}
		if m.Item(T("Unsplit")).Disabled(len(a.panes) < 2).Chosen() {
			a.do(a.unsplit)
		}
		m.Separator()
		if m.Item("English").Radio(lang != "zh").Chosen() {
			a.do(func() { a.setLang("en") })
		}
		if m.Item("中文").Radio(lang == "zh").Chosen() {
			a.do(func() { a.setLang("zh") })
		}
		m.Separator()
		if m.Item(T("Remember passwords")).Checked(a.settings.SavePasswords).Chosen() {
			a.do(a.toggleRemember)
		}
	})
	a.menuButton(c, T("Help"), func(m *ui.Menu) {
		if m.Item(T("About sshterm")).Chosen() {
			a.do(func() { a.about = true })
		}
	})
}

// menuButton is a label of the band that opens, below it, the menu build
// fills, as the menu of a menu bar opens.
func (a *app) menuButton(c *ui.Context, label string, build func(m *ui.Menu)) {
	t := c.Theme()
	b := ui.Row(c).Height(22).Shrink(0).Padding(0, 8).Radius(5).AlignItems(ui.Center).
		Cursor(ui.CursorPointer).Label(label)
	b.Children(func() {
		ui.Text(c, label).FontSize(12).TextColor(t.Text)
	})
	switch {
	case b.Pressed():
		b.Background(t.SurfacePressed)
	case b.Hovered():
		b.Background(t.SurfaceHover)
	}
	b.Menu(build)
}

// toggleRemember flips the setting the menus show, and the checkbox of
// the prompt with it.
func (a *app) toggleRemember() {
	a.settings.SavePasswords = !a.settings.SavePasswords
	a.remember = a.settings.SavePasswords
	a.saveSettingsNow()
}
