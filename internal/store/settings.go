package store

// Session is the local shell the window opens by default: the program, the
// arguments it takes, the folder it starts in and the tags that name it. A
// path that is empty means the system's own shell.
type Session struct {
	Program string   `json:"program,omitempty"`
	Args    string   `json:"args,omitempty"`
	Dir     string   `json:"dir,omitempty"`
	Tags    []string `json:"tags,omitempty"`
}

// Settings is what the app remembers about itself: the language, and
// whether to keep passwords.
type Settings struct {
	Lang          string   `json:"lang,omitempty"`
	SavePasswords bool     `json:"savePasswords,omitempty"`
	Startup       string   `json:"startup,omitempty"`
	Last          []string `json:"last,omitempty"`
	// Reconnect is whether a session dials again after its connection
	// drops; unset means yes, as a terminal usually does.
	Reconnect *bool `json:"reconnect,omitempty"`
	// Vault is whether passwords are sealed with a master password instead
	// of with this account: on, they are, and the password is asked for.
	Vault bool `json:"vault,omitempty"`
	// Font is the family of the terminal's text, a list of families as a
	// CSS family is: the system's monospaced font when empty.
	Font string `json:"font,omitempty"`
	// FontSize is the size of that text in DIPs: 13 when it is not set.
	FontSize float64 `json:"fontSize,omitempty"`
	// LineHeight is the height of the terminal's rows, as a multiple of
	// the font's own line height: 1 when it is not set.
	LineHeight float64 `json:"lineHeight,omitempty"`
	// TermTheme is "light" or "dark" for the terminal's colors, whatever
	// the window's theme is; empty follows the window.
	TermTheme string `json:"termTheme,omitempty"`
	// Bell is what a program's bell does: "sound" (the same, and the
	// default, when empty) or "none".
	Bell string `json:"bell,omitempty"`
	// CopyOnSelect copies what the pointer selects as the selection ends.
	CopyOnSelect bool `json:"copyOnSelect,omitempty"`
	// RightClick is what a secondary click does in the terminal: empty for
	// the menu, "paste", "copy" or "copyOrPaste".
	RightClick string `json:"rightClick,omitempty"`
	// Scrollback is how many megabytes of output stay above the terminal;
	// 0 keeps the library's own ten.
	Scrollback int `json:"scrollback,omitempty"`
	// Log keeps what a session puts on its screen in a file, one per
	// session; LogDir is the folder, the logs folder of the app's data
	// directory when empty. Local shells are not kept: their program has
	// no pipe this window can read.
	Log    bool   `json:"log,omitempty"`
	LogDir string `json:"logDir,omitempty"`
	// Session is 会话设置: the local shell the window opens for + and for
	// Startup → shell.
	Session *Session `json:"session,omitempty"`
	// TermPalette is the palette of the terminal's colors, apart from the
	// window's: a key of ui.PaletteNames, empty to follow the window.
	TermPalette string `json:"termPalette,omitempty"`
	// Palette is the name of the window's colors (see internal/ui/themes.go):
	// empty is mygo's own light and dark looks.
	Palette string `json:"palette,omitempty"`
	// UI is the chrome the window last showed, so the next start opens the
	// same way.
	UI *UI `json:"ui,omitempty"`
}

// UI is the window's furniture as it was left: the views stacked in each
// dock and how big the docks are. It is kept in the settings rather than the
// workspace because it is about the window, not about any session.
type UI struct {
	// DockLeft and DockRight are the panes of each side, top first, and
	// DockBottom the panes under the page, left first; each pane the views
	// it holds as tabs, as ui.ViewName names them.
	DockLeft   DockOrder `json:"dockLeft,omitempty"`
	DockRight  DockOrder `json:"dockRight,omitempty"`
	DockBottom DockOrder `json:"dockBottom,omitempty"`
	// DockLeftWidth and DockRightWidth are how wide a side was, and
	// DockBottomHeight how tall the dock under the page was; the pointer
	// drags all three. Unset means the size it starts at.
	DockLeftWidth    float32 `json:"dockLeftWidth,omitempty"`
	DockRightWidth   float32 `json:"dockRightWidth,omitempty"`
	DockBottomHeight float32 `json:"dockBottomHeight,omitempty"`
	// DockWeights is how much room each view asks for against the others of
	// its dock, by view name: what the pointer dragged the divider to. A view
	// with no weight takes an equal part, so a dock that was never dragged
	// says nothing here.
	DockWeights map[string]float32 `json:"dockWeights,omitempty"`
	// PanelOpen is whether anything was stacked; unset means yes.
	PanelOpen *bool `json:"panelOpen,omitempty"`
	// PanelView is the view the window talks about, as ui.ViewName names it.
	PanelView string `json:"panelView,omitempty"`
}

// The size and the row height of the terminal's text when the settings name
// neither, and the ones the settings show and save.
const (
	DefaultFontSize   = 13.0
	DefaultLineHeight = 1.0
)

// ReconnectOn is the reconnect setting, with what an unset one means: off.
// A tab that is dropped stays dropped until someone asks for it back, which
// is the one thing a terminal must not do behind a person's back (ADR-43).
func (s Settings) ReconnectOn() bool {
	if s.Reconnect == nil {
		return false
	}
	return *s.Reconnect
}

// How the window starts: with nothing open, with the tabs it had when it was
// last closed, or with a local shell.
const (
	StartupNone  = "none"
	StartupLast  = "last"
	StartupShell = "shell"
)

// StartupMode is the startup setting, with what an unset one means: nothing
// open. A window that opened the last session's tabs on its own would run
// programs the person did not ask for this time (ADR-43).
func (s Settings) StartupMode() string {
	switch s.Startup {
	case StartupNone, StartupLast, StartupShell:
		return s.Startup
	}
	return StartupNone
}

// LoadSettings reads the settings back, the language of the system when the
// file is not there yet or says nothing about it.
func LoadSettings(fallback string) Settings {
	s, err := loadFile[Settings]("settings.json")
	if err != nil {
		// A file that does not read back is a fresh start: the defaults
		// below, and the language of the system.
		s = Settings{}
	}
	if s.Lang == "" {
		s.Lang = fallback
	}
	return s.withDefaults()
}

// withDefaults fills in what the settings name neither of: the size and the
// row height of the terminal's text.
func (s Settings) withDefaults() Settings {
	if s.FontSize <= 0 {
		s.FontSize = DefaultFontSize
	}
	if s.LineHeight <= 0 {
		s.LineHeight = DefaultLineHeight
	}
	return s
}

// SaveSettings writes the settings back, readable by this account only.
func SaveSettings(s Settings) error {
	return saveFile("settings.json", s)
}

// SettingsPath is where the settings are saved, for the page that shows the
// folder and for the one that deletes the file.
func SettingsPath() (string, error) {
	return dataPath("settings.json")
}
