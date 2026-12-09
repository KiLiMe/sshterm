// metrics.go is the geometry the window shares: the radii one look asks for,
// named once so that a row, a card and a dialog cannot drift apart one file at
// a time. Fluent 2's scale is four for what the pointer lands on and eight for
// what holds it; a dialog's own body sits a step above both (ADR-77).
// The four that stay literal are shapes, not sizes: a chip's 10 (half of the
// 20 it comes out at), a 6×6 dot's 3, a 3 tall bar's 2, and the 1 that squares
// off a pinned tab's marker against the round dot beside it.
package ui

const (
	// RadiusControl is everything the pointer lands on: rows, buttons,
	// fields, menu items.
	RadiusControl = 4
	// RadiusCard is what holds them: cards, flyouts, popovers, settings
	// groups.
	RadiusCard = 8
	// RadiusDialog is a dialog's own body, one step above a card.
	RadiusDialog = 12
)

// The two heights the window keeps a grid on: Fluent 2's 32 is for a touch
// layout, and this one is WindTerm's dense one (MenuRowHeight is 30, Windows
// Terminal's own DIP), so a row sits at 26 and a list row at 30 (ADR-77).
const (
	// RowItem is one item the pointer lands on in a strip: a menu item, a
	// pane tab, a button that is a row rather than an icon.
	RowItem = 26
	// RowList is one row of a list or a tab strip.
	RowList = 30
)
