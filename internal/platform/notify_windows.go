package platform

import "os/exec"

func osNotify(title, body string) error {
	script := `Add-Type -AssemblyName System.Windows.Forms; $n = New-Object System.Windows.Forms.NotifyIcon; $n.Icon = [System.Drawing.SystemIcons]::Information; $n.Visible = $true; $n.ShowBalloonTip(3000, ` + quote(title) + `, ` + quote(body) + `, 'Info')`
	return exec.Command("powershell", "-NoProfile", "-Command", script).Run()
}

func quote(s string) string {
	return "'" + stringsReplace(s, "'", "''") + "'"
}

func stringsReplace(s, old, new string) string {
	out := ""
	for len(s) > 0 {
		i := indexOf(s, old)
		if i < 0 {
			return out + s
		}
		out += s[:i] + new
		s = s[i+len(old):]
	}
	return out
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
