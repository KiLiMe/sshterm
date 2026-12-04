package app

import (
	// MyGo's own texts — the menus the terminal's view builds, the strings of
	// its controls and of the editors — in 简体中文. Our i18n says the strings
	// we write; theirs are MyGo's, and it shows them in the language of the
	// app's locale.
	_ "github.com/egoist/mygo/locales/zh-Hans"

	"github.com/egoist/mygo"

	"sshterm/internal/i18n"
)

// The languages of the interface, as MyGo names them: ours are "en" and
// "zh", and MyGo's translation of its own texts to ours ships as zh-Hans.
const (
	tagEn = "en"
	tagZh = "zh-Hans"
)

// setLocale tells MyGo the language to show its own texts in. It goes
// through a variable, as the window's appearance does, so that a test can
// watch what the interface asks for without an event loop: MyGo queues the
// call for its main thread.
var setLocale = func(tag string) {
	mygo.App.SetLanguages(tagEn, tagZh)
	mygo.App.SetLocale(tag)
}

// speakMygo tells MyGo the language i18n speaks, so that the texts it says
// itself — the terminal's context menu, a clipboard with no text, the
// editors' menus — are in it too, and not English whatever the interface
// says.
func speakMygo() {
	if i18n.Lang() == "zh" {
		setLocale(tagZh)

		return
	}
	setLocale(tagEn)
}
