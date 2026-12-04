//go:build !linux

package app

// fixTextColor has nothing to fix: the other systems rasterize glyphs through
// their own APIs, which hand mygo the coverage it asked for.
func fixTextColor() bool { return true }
