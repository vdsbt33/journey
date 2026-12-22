//go:build linux

package platform

import (
	"os"
	"path/filepath"
	"strings"
)

const simpleGTKIMModule = "gtk-im-context-simple"

var knownIMDaemons = map[string]struct{}{
	"ibus-daemon":   {},
	"fcitx5":        {},
	"fcitx":         {},
	"maliit-server": {},
	"uim-xim":       {},
	"scim-launcher": {},
}

// ConfigureInputMethod sets GTK_IM_MODULE to gtk-im-context-simple on Linux
// Wayland sessions when no explicit IM configuration or running IME daemon is
// detected. GTK 4.19+ delegates dead-key/compose handling to text-input-v3 by
// default, which breaks accents on compositors like Hyprland without an IME.
func ConfigureInputMethod() {
	if mod, ok := resolveLinuxIMModule(os.Getenv, hasRunningIMDaemon); ok {
		_ = os.Setenv("GTK_IM_MODULE", mod)
	}
}

func resolveLinuxIMModule(getenv func(string) string, hasRunningIME func() bool) (string, bool) {
	if strings.TrimSpace(getenv("GTK_IM_MODULE")) != "" {
		return "", false
	}

	if strings.EqualFold(strings.TrimSpace(getenv("GDK_BACKEND")), "x11") {
		return "", false
	}

	isWayland := strings.TrimSpace(getenv("WAYLAND_DISPLAY")) != "" ||
		strings.EqualFold(strings.TrimSpace(getenv("XDG_SESSION_TYPE")), "wayland")
	if !isWayland {
		return "", false
	}

	xmod := strings.ToLower(strings.TrimSpace(getenv("XMODIFIERS")))
	if strings.Contains(xmod, "@im=") &&
		!strings.Contains(xmod, "@im=none") &&
		!strings.Contains(xmod, "@im=local") {
		return "", false
	}

	qtim := strings.ToLower(strings.TrimSpace(getenv("QT_IM_MODULE")))
	if qtim != "" && qtim != "simple" && qtim != "none" && qtim != "wayland" {
		return "", false
	}

	if hasRunningIME != nil && hasRunningIME() {
		return "", false
	}

	return simpleGTKIMModule, true
}

func hasRunningIMDaemon() bool {
	return hasRunningIMDaemonInProc("/proc")
}

func hasRunningIMDaemonInProc(procDir string) bool {
	entries, err := os.ReadDir(procDir)
	if err != nil {
		return false
	}

	for _, entry := range entries {
		if !entry.IsDir() || !isNumericPID(entry.Name()) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(procDir, entry.Name(), "comm"))
		if err != nil {
			continue
		}
		comm := strings.TrimSpace(string(data))
		if _, ok := knownIMDaemons[comm]; ok {
			return true
		}
	}
	return false
}

func isNumericPID(name string) bool {
	if name == "" {
		return false
	}
	for i := 0; i < len(name); i++ {
		if name[i] < '0' || name[i] > '9' {
			return false
		}
	}
	return true
}
