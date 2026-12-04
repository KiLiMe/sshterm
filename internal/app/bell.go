package app

// bellEnabled says whether a program's bell is heard: off only when the
// settings say so, as the sound of a busy build would otherwise carry.
func (a *App) bellEnabled() bool { return a.Settings.Bell != "none" }
