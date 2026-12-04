// Package i18n is the text of the interface: English as written in the
// code, Chinese where the map has it. It knows nothing about the window,
// so anything that shows text can ask it.
package i18n

// lang is the language of the interface, "en" or "zh".
var lang = "en"

// Set is the language the interface speaks from now on.
func Set(l string) {
	lang = l
}

// Lang is the language the interface speaks, "en" or "zh".
func Lang() string {
	return lang
}

// T is the text of the interface in that language.
func T(s string) string {
	if lang == "zh" {
		if v, ok := zh[s]; ok && v != "" {
			return v
		}
	}
	return s
}
