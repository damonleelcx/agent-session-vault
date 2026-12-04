package schedule

import "fmt"

// Plan is the files and the one command that registers or removes the timer.
// It does not run that command.
func Plan(goos, action, exe string) (files map[string]string, argv []string, err error) {
	switch action {
	case "install", "uninstall":
	default:
		return nil, nil, fmt.Errorf("schedule action %q", action)
	}
	files = map[string]string{}
	switch goos {
	case "windows":
		if action == "install" {
			files[`asv-scan.xml`] = windowsTask(exe)
			argv = []string{"schtasks", "/Create", "/TN", `\asv-scan`, "/XML", `asv-scan.xml`, "/F"}
			return files, argv, nil
		}
		return nil, []string{"schtasks", "/Delete", "/TN", `\asv-scan`, "/F"}, nil
	case "darwin":
		if action == "install" {
			files["Library/LaunchAgents/asv.scan.plist"] = launchd(exe)
			argv = []string{"launchctl", "bootstrap", "gui", "Library/LaunchAgents/asv.scan.plist"}
			return files, argv, nil
		}
		return nil, []string{"launchctl", "bootout", "gui", "Library/LaunchAgents/asv.scan.plist"}, nil
	default:
		if action == "install" {
			files[".config/systemd/user/asv-scan.timer"] = systemd(exe)
			argv = []string{"systemctl", "--user", "enable", "--now", "asv-scan.timer"}
			return files, argv, nil
		}
		return nil, []string{"systemctl", "--user", "disable", "--now", "asv-scan.timer"}, nil
	}
}
