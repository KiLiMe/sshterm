package app

// disconnect.go: 会话 → 断开会话, the half of 关闭标签页 that keeps the tab.
// The connection goes, the terminal and its scrollback stay, the banner says
// who closed it — and 重新连接 dials again in the same tab (ADR-71).

import (
	"log"

	"sshterm/internal/i18n"
)

// Disconnect closes the connection of the session in front and keeps its tab:
// the terminal stays with what it showed, the banner says the window closed it,
// and the automatic redial stays out of it — a drop the user asked for is not a
// link to try again. A local shell has no connection to close, only a program,
// so there is nothing here to do for one.
func (a *App) Disconnect() {
	s := a.active()
	if s == nil || s.IsClosed() || s.Conn == nil || s.Dead() {
		return
	}
	// The mark goes on before the close: the reader that ends with the
	// connection asks it, and it is the drop's own word.
	s.SetDetached(true)
	s.EndWith(i18n.T("Disconnected"))
	// The terminal's reader ends with the connection; what it already read
	// stays on screen, which is the whole point of keeping the tab.
	if err := s.Conn.Close(); err != nil {
		log.Printf("disconnect %s: %v", s.Host.Label(), err)
	}
	a.SyncTitle()
	a.Invalidate()
}
