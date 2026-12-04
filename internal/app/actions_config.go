package app

import (
	"log"
	"maps"
	"math"
	"slices"
	"strings"

	"sshterm/internal/i18n"
	"sshterm/internal/store"
	"sshterm/internal/ui"

	"github.com/egoist/mygo/plugins/terminal"
)

// Palette paints the window with a named theme, or with mygo's own when the
// name is empty, and remembers it for the next start.
func (a *App) Palette(name string) {
	if a.Settings.Palette == name {
		return
	}
	a.Settings.Palette = name
	a.savedLook()
}

// OpenSessionSettings opens 会话设置 in a window of its own (ADR-68) on a copy of
// the session kept, so Cancel changes nothing. A second 会话设置 brings the
// window it already has to the front rather than start the copy over.
func (a *App) OpenSessionSettings() {
	if !a.hasForm(formSession) {
		s := store.Session{}
		if a.Settings.Session != nil {
			s = *a.Settings.Session
			s.Tags = append([]string(nil), s.Tags...)
		}
		a.SessionForm, a.SessionTagDraft = s, ""
	}
	a.SessionOpen = true
	a.openForm(formSession)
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
	a.saveSettingsQuietly()
	a.Invalidate()
}

// TerminalPalette is the terminal's colors apart from the window's: the
// palette it names, empty to follow the window.
func (a *App) TerminalPalette(name string) {
	if a.Settings.TermPalette == name {
		return
	}
	a.Settings.TermPalette = name
	a.savedLook()
}

// RememberUI keeps the chrome the window shows now, so the next start opens
// the same way: the views stacked in each dock, how big the docks are, and
// how much room each view asked for.
func (a *App) RememberUI() {
	open := a.PanelOpen
	docks := a.Docks()
	u := store.UI{
		PanelOpen:        &open,
		PanelView:        ui.ViewName(a.PanelView),
		DockLeft:         store.DockOrder(docks["left"]),
		DockRight:        store.DockOrder(docks["right"]),
		DockBottom:       store.DockOrder(docks["bottom"]),
		DockLeftWidth:    ui.ClampDockWidth("left", a.DockLWidth),
		DockRightWidth:   ui.ClampDockWidth("right", a.DockRWidth),
		DockBottomHeight: ui.ClampDockHeight(a.DockBHeight),
		DockWeights:      dockWeights(a.DockWeights),
	}
	if sameChrome(&u, a.Settings.UI) {
		return
	}
	a.Settings.UI = &u
	a.saveSettingsQuietly()
}

// ResizeDock moves the edge of a dock by d: the size itself, which RememberUI
// writes once the pointer is let go. A side takes the room sideways, the dock
// under the page takes it up and down.
func (a *App) ResizeDock(side string, d float32) {
	switch side {
	case "right":
		a.DockRWidth = ui.ClampDockWidth(side, ui.ClampDockWidth(side, a.DockRWidth)+d)
	case "bottom":
		a.DockBHeight = ui.ClampDockHeight(a.DockBHeight) + d
		a.DockBHeight = ui.ClampDockHeight(a.DockBHeight)
	default:
		a.DockLWidth = ui.ClampDockWidth(side, ui.ClampDockWidth(side, a.DockLWidth)+d)
	}
	a.Invalidate()
}

// ResetDock puts a dock back to the size it starts at.
func (a *App) ResetDock(side string) {
	switch side {
	case "right":
		a.DockRWidth = ui.DefaultDockWidth(side)
	case "bottom":
		a.DockBHeight = ui.DefaultDockHeight()
	default:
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
	if x.DockBottomHeight != y.DockBottomHeight {
		return false
	}
	if !maps.Equal(x.DockWeights, y.DockWeights) {
		return false
	}
	if !sameDocks(x.DockLeft, y.DockLeft) || !sameDocks(x.DockRight, y.DockRight) {
		return false
	}
	if !sameDocks(x.DockBottom, y.DockBottom) {
		return false
	}
	return true
}

// sameDocks compares two saved docks: the panes in order, and the tabs of
// each.
func sameDocks(x, y store.DockOrder) bool {
	return slices.EqualFunc(x, y, func(a, b []string) bool { return slices.Equal(a, b) })
}

// dockWeights is what the dividers were dragged to, without the weights that
// say nothing: a pane that takes an equal part keeps no number in the file.
// A share of exactly 1 is one of those — a dock of one pane.
func dockWeights(weights map[string]float32) map[string]float32 {
	kept := map[string]float32{}
	for name, w := range weights {
		if w > 0 && w != 1 && !math.IsInf(float64(w), 0) && !math.IsNaN(float64(w)) {
			kept[name] = w
		}
	}
	if len(kept) == 0 {
		return nil
	}
	return kept
}

// saveSettingsQuietly writes the settings back, complaining to the log only:
// nothing the user can do about a file they cannot write.
func (a *App) saveSettingsQuietly() {
	if err := saveSettings(a.Settings); err != nil {
		log.Printf("save settings: %v", err)
	}
}

// savedLook remembers the look the user just chose: the settings file, and the
// terminals that are already open.
func (a *App) savedLook() {
	a.saveSettingsQuietly()
	a.applyLook()
	a.Invalidate()
}

// SaveSettings is the settings page's Save: what it edited is remembered, and
// every open terminal takes the new look at once.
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
	a.saveSettingsQuietly()
	// The terminals that are open take the new font and colors at once,
	// so that the page shows what it does while it is open.
	a.applyLook()
}

type lookSetter interface {
	SetFont(terminal.Font)
	SetTheme(theme, dark *terminal.Theme)
}

// applyLook gives every open terminal the font and colors the settings name
// now. The terminal guards its own state, so this is safe from the UI
// thread while one is drawing. The session's Terminal interface is what the
// model needs, not what a terminal can be told, so the two setters are
// asked for by type.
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
	speakMygo()
	a.SaveSettings()
}

// wantsPassword reports whether the server turned the attempt down for
// want of credentials, which a password prompt can fix.
func wantsPassword(err error) bool {
	msg := err.Error()
	return strings.Contains(msg, "unable to authenticate") ||
		strings.Contains(msg, "no credentials")
}
