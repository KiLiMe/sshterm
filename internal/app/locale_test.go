package app

import (
	"testing"

	"sshterm/internal/i18n"
)

// The terminal's menu, the editors' and the strings MyGo says itself are
// MyGo's, and follow the app's locale: they must speak what the interface
// speaks, or half the window is Chinese and half English.
func TestMygoSpeaksTheLanguageOfTheInterface(t *testing.T) {
	wasLang := i18n.Lang()
	t.Cleanup(func() { i18n.Set(wasLang) })

	var asked []string
	wasSet := setLocale
	t.Cleanup(func() { setLocale = wasSet })
	setLocale = func(tag string) { asked = append(asked, tag) }

	for _, tt := range []struct {
		lang, tag string
	}{
		{"zh", tagZh},
		{"en", tagEn},
	} {
		i18n.Set(tt.lang)
		speakMygo()
		if len(asked) == 0 || asked[len(asked)-1] != tt.tag {
			t.Fatalf("i18n says %q, but MyGo was told %v, not %q", tt.lang, asked, tt.tag)
		}
	}
}
