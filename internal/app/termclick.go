package app

// What a secondary click does in the terminal, as the settings name it.

import "github.com/egoist/mygo/plugins/terminal"

// rightClickOf is the action the name says: empty and "menu" show the
// context menu, "paste" pastes, "copy" copies and "copyOrPaste" copies when
// there is a selection and pastes when there is none.
func rightClickOf(name string) (terminal.RightClickAction, bool) {
	switch name {
	case "paste":
		return terminal.RightClickPaste, true
	case "copy":
		return terminal.RightClickCopy, true
	case "copyOrPaste":
		return terminal.RightClickCopyOrPaste, true
	}
	return terminal.RightClickContextMenu, name == "" || name == "menu"
}
