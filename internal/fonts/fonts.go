package fonts

import (
	"os/exec"
	"runtime"
	"sort"
	"strings"
)

// ListSystemFonts returns available system font families with "Inter" first.
func ListSystemFonts() []string {
	seen := map[string]struct{}{
		"Inter": {},
	}
	var others []string

	add := func(name string) {
		name = strings.TrimSpace(name)
		if name == "" {
			return
		}
		if _, ok := seen[name]; ok {
			return
		}
		seen[name] = struct{}{}
		others = append(others, name)
	}

	switch runtime.GOOS {
	case "linux":
		out, err := exec.Command("fc-list", ":", "family").Output()
		if err == nil {
			for _, line := range strings.Split(string(out), "\n") {
				primary := strings.SplitN(line, ",", 2)[0]
				add(primary)
			}
		}
	case "darwin":
		out, err := exec.Command("sh", "-c", `system_profiler SPFontsDataType 2>/dev/null | awk -F': ' '/Family:/{print $2}'`).Output()
		if err == nil {
			for _, line := range strings.Split(string(out), "\n") {
				add(line)
			}
		}
	case "windows":
		out, err := exec.Command("powershell", "-NoProfile", "-Command",
			`Add-Type -AssemblyName System.Drawing; (New-Object System.Drawing.Text.InstalledFontCollection).Families | ForEach-Object { $_.Name }`).Output()
		if err == nil {
			for _, line := range strings.Split(string(out), "\n") {
				add(line)
			}
		}
	}

	sort.Slice(others, func(i, j int) bool {
		return strings.ToLower(others[i]) < strings.ToLower(others[j])
	})

	result := make([]string, 0, 1+len(others))
	result = append(result, "Inter")
	result = append(result, others...)
	return result
}
