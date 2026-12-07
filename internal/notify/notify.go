package notify

import (
	"os/exec"
	"runtime"
	"strings"
)

// Send dispatches a native OS desktop notification asynchronously.
func Send(title, body string) {
	go func() {
		switch runtime.GOOS {
		case "linux":
			_ = exec.Command("notify-send", "-a", "Day Rune", title, body).Run()
		case "darwin":
			script := `display notification "` + escapeAppleScript(body) + `" with title "` + escapeAppleScript(title) + `"`
			_ = exec.Command("osascript", "-e", script).Run()
		case "windows":
			ps := `[Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType = WindowsRuntime] > $null; ` +
				`$t = [Windows.UI.Notifications.ToastNotificationManager]::GetTemplateContent([Windows.UI.Notifications.ToastTemplateType]::ToastText02); ` +
				`$n = $t.GetElementsByTagName("text"); $n.Item(0).AppendChild($t.CreateTextNode("` + escapePS(title) + `")) > $null; ` +
				`$n.Item(1).AppendChild($t.CreateTextNode("` + escapePS(body) + `")) > $null; ` +
				`[Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier("Day Rune").Show([Windows.UI.Notifications.ToastNotification]::new($t))`
			_ = exec.Command("powershell", "-NoProfile", "-Command", ps).Run()
		}
	}()
}

func escapeAppleScript(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	return strings.ReplaceAll(s, `"`, `\"`)
}

func escapePS(s string) string {
	s = strings.ReplaceAll(s, `"`, `\"`)
	return strings.ReplaceAll(s, "`", "``")
}
