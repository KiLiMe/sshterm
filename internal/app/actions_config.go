package app

import (
	"log"
	"path/filepath"
	"sshterm/internal/i18n"
	"sshterm/internal/store"
	"sshterm/internal/ui"
	"strings"

	"github.com/egoist/mygo/plugins/terminal"
)

// TabColor paints the tab of a host, and remembers the colour with it: the
// empty name takes the colour of the theme back.
// Palette paints the window with a named theme, or with mygo's own when the
// name is empty, and remembers it for the next start.
func (a *App) Palette(name string) {
	if a.Settings.Palette == name {
		return
	}
	a.Settings.Palette = name
	if err := store.SaveSettings(a.Settings); err != nil {
		log.Printf("save settings: %v", err)
	}
	a.applyLook()
	a.Invalidate()
}

// OpenSessionSettings opens 会话设置 on a copy of the session kept, so
// Cancel changes nothing.
func (a *App) OpenSessionSettings() {
	s := store.Session{}
	if a.Settings.Session != nil {
		s = *a.Settings.Session
		s.Tags = append([]string(nil), s.Tags...)
	}
	a.SessionForm, a.SessionTagDraft, a.SessionOpen = s, "", true
	a.Invalidate()
}

// SaveSession keeps the local shell the window opens. Everything empty is
// the same as nothing chosen.
func (a *App) SaveSession(s store.Session) {
	s.Program = strings.TrimSpace(s.Program)
	s.Args = strings.TrimSpace(s.Args)
	s.Dir = strings.TrimSpace(s.Dir)
	if s.Program == "" && s.Args == "" && s.Dir == "" && len(s.Tags) == 0 {
		a.Settings.Session = nil
	} else {
		a.Settings.Session = &s
	}
	if err := store.SaveSettings(a.Settings); err != nil {
		log.Printf("save settings: %v", err)
	}
	a.Invalidate()
}

// localShellName is the program the local shell runs, as the panel names
// it.
func (a *App) localShellName() string {
	if s := a.Settings.Session; s != nil && s.Program != "" {
		return filepath.Base(s.Program)
	}
	name, _ := defaultShell()
	return name
}

// TerminalPalette is the terminal's colors apart from the window's: the
// palette it names, empty to follow the window.
func (a *App) TerminalPalette(name string) {
	if a.Settings.TermPalette == name {
		return
	}
	a.Settings.TermPalette = name
	if err := store.SaveSettings(a.Settings); err != nil {
		log.Printf("save settings: %v", err)
	}
	a.applyLook()
	a.Invalidate()
}

// RememberUI keeps the chrome the window shows now, so the next start opens
// the same way: the views stacked in each dock, how wide the docks are, and
// the rail buttons that are turned off.
func (a *App) RememberUI() {
	open, labels := a.PanelOpen, a.RailLabels
	u := store.UI{
		PanelOpen:      &open,
		PanelView:      ui.ViewName(a.PanelView),
		Labels:         &labels,
		DockLeft:       dockNames(a.DockLeft),
		DockRight:      dockNames(a.DockRight),
		DockLeftWidth:  ui.ClampDockWidth("left", a.DockLWidth),
		DockRightWidth: ui.ClampDockWidth("right", a.DockRWidth),
	}
	for slot := ui.ViewHosts; slot <= ui.ViewHistory; slot++ {
		if side := a.SideOf(slot); side != "left" {
			if u.RailSides == nil {
				u.RailSides = map[string]string{}
			}
			u.RailSides[ui.ViewName(slot)] = side
		}
	}
	for slot, off := range a.RailOff {
		if name := ui.RailSlotName(slot); off && name != "" {
			u.Rail = append(u.Rail, name)
		}
	}
	if sameChrome(&u, a.Settings.UI) {
		return
	}
	a.Settings.UI = &u
	if err := store.SaveSettings(a.Settings); err != nil {
		log.Printf("save settings: %v", err)
	}
}

// resizeDockTop is where a dock drag starts from when nothing moved it yet.

// ResizeDock moves the edge of a dock by dx: the width itself, which
// RememberUI writes once the pointer is let go.
func (a *App) ResizeDock(side string, dx float32) {
	if side == "right" {
		a.DockRWidth = ui.ClampDockWidth(side, ui.ClampDockWidth(side, a.DockRWidth)+dx)
	} else {
		a.DockLWidth = ui.ClampDockWidth(side, ui.ClampDockWidth(side, a.DockLWidth)+dx)
	}
	a.Invalidate()
}

// ResetDock puts a dock back to the width it starts at.
func (a *App) ResetDock(side string) {
	if side == "right" {
		a.DockRWidth = ui.DefaultDockWidth(side)
	} else {
		a.DockLWidth = ui.DefaultDockWidth(side)
	}
	a.RememberUI()
	a.Invalidate()
}

// sameOpen compares two remembered panel states, where nil is yes.
func sameOpen(x, y *bool) bool {
	v := func(b *bool) bool { return b == nil || *b }
	return v(x) == v(y)
}

// sameChrome compares two remembered chromes, so that a frame that changes
// nothing does not write the settings again.
func sameChrome(x, y *store.UI) bool {
	if x == nil || y == nil {
		return x == y
	}
	if x.PanelView != y.PanelView || !sameOpen(x.PanelOpen, y.PanelOpen) {
		return false
	}
	if x.DockLeftWidth != y.DockLeftWidth || x.DockRightWidth != y.DockRightWidth {
		return false
	}
	if !sameNames(x.DockLeft, y.DockLeft) || !sameNames(x.DockRight, y.DockRight) {
		return false
	}
	if len(x.Rail) != len(y.Rail) {
		return false
	}
	for i := range x.Rail {
		if x.Rail[i] != y.Rail[i] {
			return false
		}
	}
	return true
}

// sameNames compares two lists of names in order.
func sameNames(x, y []string) bool {
	if len(x) != len(y) {
		return false
	}
	for i := range x {
		if x[i] != y[i] {
			return false
		}
	}
	return true
}

// dockNames is what a dock stacks, as the settings spell it.
func dockNames(views []int) []string {
	if len(views) == 0 {
		return nil
	}
	names := make([]string, len(views))
	for i, v := range views {
		names[i] = ui.ViewName(v)
	}
	return names
}

// dockViews is the views a saved dock names, in order, skipping the ones
// this build does not know.
func dockViews(names []string) []int {
	views := make([]int, 0, len(names))
	for _, name := range names {
		views = append(views, ui.ParseView(name))
	}
	return views
}

// saveSettingsNow writes the settings back, complaining to the log only:
// nothing the user can do about a file they cannot write.
func (a *App) SaveSettings() {
	// The setting is a pointer whose nil means yes; the checkbox keeps the
	// value, under a name the Reconnect method does not take.
	r := a.State.Reconnect
	a.Settings.Reconnect = &r
	// The master password is the settings dialog's to change: turning the
	// vault on or off re-seals every password, and typing it while it is
	// still locked opens it for this run.
	switch {
	case a.State.Vault != a.Settings.Vault:
		if err := a.SetVault(a.State.VaultPassword, a.State.Vault); err != nil {
			log.Printf("vault: %v", err)
			a.State.Vault = a.Settings.Vault
		}
		a.State.VaultPassword = ""
	case a.State.Vault && a.State.VaultPassword != "":
		var err error
		if a.VaultLocked() {
			err = a.UnlockVault(a.State.VaultPassword)
		} else {
			// The vault is open, so a password typed here is a new one:
			// every saved password is sealed with it.
			err = a.SetVault(a.State.VaultPassword, true)
		}
		if err != nil {
			log.Printf("vault: %v", err)
		} else {
			a.State.VaultPassword = ""
		}
	}
	if err := saveSettings(a.Settings); err != nil {
		log.Printf("save settings: %v", err)
	}
	// The terminals that are open take the new font and colors at once,
	// so that the page shows what it does while it is open.
	a.applyLook()
}

// applyLook gives every open terminal the font and colors the settings name
// now. The terminal guards its own state, so this is safe from the UI
// thread while one is drawing. The session's Terminal interface is what the
// model needs, not what a terminal can be told, so the two setters are
// asked for by type.
type lookSetter interface {
	SetFont(terminal.Font)
	SetTheme(theme, dark *terminal.Theme)
}

func (a *App) applyLook() {
	font, theme := a.termLook()
	for _, p := range a.Tabs.Panes {
		for _, s := range p.Tabs {
			if s.Term == nil {
				continue
			}
			if t, ok := s.Term.(lookSetter); ok {
				t.SetFont(font)
				t.SetTheme(theme, nil)
			}
		}
	}
}

// setLang switches the language of the interface and remembers it.
func (a *App) SetLang(l string) {
	if l == lang() {
		return
	}
	a.Settings.Lang = l
	i18n.Set(l)
	a.SaveSettings()
}

// wantsPassword reports whether the server turned the attempt down for
// want of credentials, which a password prompt can fix.
func wantsPassword(err error) bool {
	msg := err.Error()
	return strings.Contains(msg, "unable to authenticate") ||
		strings.Contains(msg, "no credentials")
}
