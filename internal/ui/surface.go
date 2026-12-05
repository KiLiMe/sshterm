package ui

// Surface is one of the windows the app keeps beside the session. Each is a
// window of its own — the connection form, the settings, the tunnels, the card
// about the program, the settings of the local shell, the report of an import
// (ADR-68, ADR-74) — so it can be moved past the edge of the screen, opens
// where it was left, and stays open while another one is (ADR-67). The app
// opens and closes them; the interface only asks, by name.
type Surface int

const (
	// SurfaceConnect is the connection form: 新建连接 and 编辑连接.
	SurfaceConnect Surface = iota
	// SurfaceSession is the settings of the local shell: 会话 → 首选项 → 会话设置.
	SurfaceSession
	// SurfaceSettings is the settings page.
	SurfaceSettings
	// SurfaceTunnels is the list of tunnels of the window's host.
	SurfaceTunnels
	// SurfaceAbout is the card about the program.
	SurfaceAbout
	// SurfaceImport is what an import of ~/.ssh/config brought in.
	SurfaceImport
)
