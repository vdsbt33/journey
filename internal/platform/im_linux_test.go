//go:build linux

package platform

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveLinuxIMModule(t *testing.T) {
	tests := []struct {
		name          string
		env           map[string]string
		hasRunningIME bool
		wantMod       string
		wantOK        bool
	}{
		{
			name: "wayland via WAYLAND_DISPLAY without IME",
			env: map[string]string{
				"WAYLAND_DISPLAY": "wayland-1",
			},
			wantMod: simpleGTKIMModule,
			wantOK:  true,
		},
		{
			name: "wayland via XDG_SESSION_TYPE without IME",
			env: map[string]string{
				"XDG_SESSION_TYPE": "wayland",
			},
			wantMod: simpleGTKIMModule,
			wantOK:  true,
		},
		{
			name: "respects explicit GTK_IM_MODULE=ibus",
			env: map[string]string{
				"WAYLAND_DISPLAY": "wayland-1",
				"GTK_IM_MODULE":   "ibus",
			},
			wantMod: "",
			wantOK:  false,
		},
		{
			name: "respects explicit GTK_IM_MODULE=wayland",
			env: map[string]string{
				"WAYLAND_DISPLAY": "wayland-1",
				"GTK_IM_MODULE":   "wayland",
			},
			wantMod: "",
			wantOK:  false,
		},
		{
			name: "skips when GDK_BACKEND=x11 under wayland",
			env: map[string]string{
				"WAYLAND_DISPLAY": "wayland-1",
				"GDK_BACKEND":     "x11",
			},
			wantMod: "",
			wantOK:  false,
		},
		{
			name: "skips on pure X11 session",
			env: map[string]string{
				"DISPLAY": ":0",
			},
			wantMod: "",
			wantOK:  false,
		},
		{
			name: "skips when XMODIFIERS specifies fcitx",
			env: map[string]string{
				"WAYLAND_DISPLAY": "wayland-1",
				"XMODIFIERS":      "@im=fcitx",
			},
			wantMod: "",
			wantOK:  false,
		},
		{
			name: "allows XMODIFIERS=@im=none",
			env: map[string]string{
				"WAYLAND_DISPLAY": "wayland-1",
				"XMODIFIERS":      "@im=none",
			},
			wantMod: simpleGTKIMModule,
			wantOK:  true,
		},
		{
			name: "skips when QT_IM_MODULE specifies fcitx",
			env: map[string]string{
				"WAYLAND_DISPLAY": "wayland-1",
				"QT_IM_MODULE":    "fcitx",
			},
			wantMod: "",
			wantOK:  false,
		},
		{
			name: "allows QT_IM_MODULE=simple",
			env: map[string]string{
				"WAYLAND_DISPLAY": "wayland-1",
				"QT_IM_MODULE":    "simple",
			},
			wantMod: simpleGTKIMModule,
			wantOK:  true,
		},
		{
			name: "skips when IME daemon is running",
			env: map[string]string{
				"WAYLAND_DISPLAY": "wayland-1",
			},
			hasRunningIME: true,
			wantMod:       "",
			wantOK:        false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			getenv := func(k string) string { return tc.env[k] }
			gotMod, gotOK := resolveLinuxIMModule(getenv, func() bool { return tc.hasRunningIME })
			if gotMod != tc.wantMod || gotOK != tc.wantOK {
				t.Fatalf("resolveLinuxIMModule() = (%q, %v), want (%q, %v)", gotMod, gotOK, tc.wantMod, tc.wantOK)
			}
		})
	}
}

func TestHasRunningIMDaemonInProc(t *testing.T) {
	writeComm := func(t *testing.T, root, pid, comm string) {
		t.Helper()
		dir := filepath.Join(root, pid)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", dir, err)
		}
		if err := os.WriteFile(filepath.Join(dir, "comm"), []byte(comm), 0o644); err != nil {
			t.Fatalf("write comm for %s: %v", pid, err)
		}
	}

	t.Run("no IM daemon", func(t *testing.T) {
		dir := t.TempDir()
		writeComm(t, dir, "100", "ghostty\n")
		writeComm(t, dir, "self", "fcitx5\n") // non-numeric dir must be ignored
		if hasRunningIMDaemonInProc(dir) {
			t.Fatal("expected false when no known IM daemon PID exists")
		}
	})

	t.Run("fcitx5 running", func(t *testing.T) {
		dir := t.TempDir()
		writeComm(t, dir, "100", "ghostty\n")
		writeComm(t, dir, "200", "fcitx5\n")
		if !hasRunningIMDaemonInProc(dir) {
			t.Fatal("expected true when fcitx5 is running")
		}
	})

	t.Run("ibus-daemon running", func(t *testing.T) {
		dir := t.TempDir()
		writeComm(t, dir, "300", "ibus-daemon\n")
		if !hasRunningIMDaemonInProc(dir) {
			t.Fatal("expected true when ibus-daemon is running")
		}
	})
}
