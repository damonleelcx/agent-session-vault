package discover

import "path/filepath"

// Host is one VS Code-family product. Paths come from 技术方案 D13.2.
type Host struct {
	Name string
}

// Env is the view of a machine the discovery code is allowed to use.
// The operating system is a field on Env, filled in by internal/platform.
type Env struct {
	GOOS      string
	Home      string
	AppData   string
	XDGConfig string
}

// Hosts is the single table. Adding a product is one line.
var Hosts = []Host{
	{Name: "Code"},
	{Name: "Code - Insiders"},
	{Name: "VSCodium"},
	{Name: "Cursor"},
	{Name: "Windsurf"},
	{Name: "Trae"},
	{Name: "Trae CN"},
	{Name: "Qoder"},
	{Name: "CodeBuddy"},
}

// UserDir is <host>/User for a normal install on this env.
func (h Host) UserDir(env Env) string {
	switch env.GOOS {
	case "windows":
		return filepath.Join(env.AppData, h.Name, "User")
	case "darwin":
		return filepath.Join(env.Home, "Library", "Application Support", h.Name, "User")
	default:
		base := env.XDGConfig
		if base == "" {
			base = filepath.Join(env.Home, ".config")
		}
		return filepath.Join(base, h.Name, "User")
	}
}
