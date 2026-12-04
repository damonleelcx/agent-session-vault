package schedule

import "strings"

// Render returns the unit text for one platform. It does not register anything.
func Render(goos, exe string) string {
	switch goos {
	case "windows":
		return windowsTask(exe)
	case "darwin":
		return launchd(exe)
	default:
		return systemd(exe)
	}
}

func windowsTask(exe string) string {
	return `<Task>
  <Triggers>
    <LogonTrigger><Enabled>true</Enabled></LogonTrigger>
    <TimeTrigger>
      <Repetition><Interval>PT6H</Interval></Repetition>
      <StartBoundary>2026-01-01T00:00:00</StartBoundary>
    </TimeTrigger>
  </Triggers>
  <Settings>
    <StartWhenAvailable>true</StartWhenAvailable>
  </Settings>
  <Actions><Exec><Command>` + exe + `</Command><Arguments>scan</Arguments></Exec></Actions>
</Task>`
}

func launchd(exe string) string {
	return `<?xml version="1.0"?>
<plist version="1.0"><dict>
<key>Label</key><string>asv.scan</string>
<key>ProgramArguments</key><array><string>` + exe + `</string><string>scan</string></array>
<key>RunAtLoad</key><true/>
<key>StartInterval</key><integer>21600</integer>
</dict></plist>`
}

func systemd(exe string) string {
	return "[Unit]\nDescription=asv scan\n\n[Timer]\nOnBootSec=1m\nOnUnitActiveSec=6h\nPersistent=true\n\n[Service]\nExecStart=" + exe + " scan\n"
}

func MissedRun(text string) bool {
	return strings.Contains(text, "StartWhenAvailable") || strings.Contains(text, "Persistent=true") || strings.Contains(text, "RunAtLoad")
}
