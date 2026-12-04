// caption.go hands the desktop the chrome it draws around the page in the
// theme's colors: the title bar, which it paints in its own blue otherwise,
// and the popup menus, which it paints light while it thinks the app is light.
package app

import (
	"github.com/egoist/mygo"
	myui "github.com/egoist/mygo/ui"
)

// syncChrome hands the theme's colors to the title bar, and the theme's
// appearance to the menus, when they change. The theme is known in the frame,
// so it runs there, on the UI thread, where the window may be touched at all.
func (a *App) syncChrome() {
	th := a.WindowTheme()
	a.syncMenus(th)
	dark := uint32(0)
	if th.Dark {
		dark = 1
	}
	want := [4]uint32{colorref(th.Surface), colorref(th.Text), colorref(th.Border), dark}
	if a.Win == nil || want == a.caption {
		return
	}
	a.caption = want
	tintCaption(a.Win.NativeHandle(), want)
}

// setAppearance hands mygo the appearance the menus the desktop draws take. A
// variable, so that a test needs no event loop: mygo runs the call on the
// thread of a running app, and waits for it.
var setAppearance = mygo.Theme.SetSource

// syncMenus tells mygo the appearance the window draws. The popup menus of a
// tab, a row or a terminal are the desktop's, not ours: mygo hands them the
// appearance it holds, one for the whole process, which follows the system
// until it is told otherwise, and the darkest theme on a light desktop left
// them white.
func (a *App) syncMenus(th *myui.Theme) {
	want := mygo.ThemeLight
	if th.Dark {
		want = mygo.ThemeDark
	}
	if a.menus == want {
		return
	}
	a.menus = want
	setAppearance(want)
}

// colorref is a myui color as a frame takes it: 0x00BBGGRR, blue in the low
// byte, the way Windows has always spelled one.
func colorref(c myui.Color) uint32 {
	return uint32(c.R) | uint32(c.G)<<8 | uint32(c.B)<<16
}
