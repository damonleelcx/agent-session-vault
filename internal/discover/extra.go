package discover

import "path/filepath"

// VariantDirs lists portable, Flatpak, and Snap user directories for one host.
func VariantDirs(env Env, host Host) []string {
	switch env.GOOS {
	case "windows":
		return []string{filepath.Join(env.Home, host.Name+"-portable", "data", "user-data", "User")}
	case "darwin":
		return []string{host.UserDir(env)}
	default:
		return []string{
			filepath.Join(env.Home, ".var", "app", "com."+host.Name, "config", host.Name, "User"),
			filepath.Join(env.Home, "snap", host.Name, "current", ".config", host.Name, "User"),
		}
	}
}

// WSLPair is the UNC path and the wsl.localhost path for one distro.
func WSLPair(name string) []Root {
	return []Root{
		{Tool: "wsl", Path: `\\wsl$\` + name + `\home`, Label: name},
		{Tool: "wsl", Path: `\\wsl.localhost\` + name + `\home`, Label: name},
	}
}

// DedupeWSL keeps one root per distro. Other tools are left as they are.
func DedupeWSL(in []Root) []Root {
	seen := map[string]bool{}
	var out []Root
	for _, root := range in {
		if root.Tool != "wsl" {
			out = append(out, root)
			continue
		}
		if seen[root.Label] {
			continue
		}
		seen[root.Label] = true
		out = append(out, root)
	}
	return out
}
