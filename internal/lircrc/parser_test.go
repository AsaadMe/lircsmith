package lircrc

import (
	"os"
	"path/filepath"
	"testing"
)

const sampleLircrc = `
begin
    prog = irexec
    button = KEY_RIGHT
    config = if [ -e /tmp/mpvsocket ]; then echo '{"command": ["seek", 10] }' | socat - /tmp/mpvsocket; fi
end

begin
    prog = irexec
    button = KEY_LEFT
    config = if [ -e /tmp/mpvsocket ]; then echo '{"command": ["seek", -10] }' | socat - /tmp/mpvsocket; fi
end

begin
    prog = irexec
    button = KEY_ENTER
    config = if [ -e /tmp/mpvsocket ]; then echo '{"command": ["cycle", "pause"] }' | socat - /tmp/mpvsocket; fi
end
`

func TestParseAndWriteLircrc(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".lircrc")

	if err := os.WriteFile(path, []byte(sampleLircrc), 0644); err != nil {
		t.Fatalf("write sample: %v", err)
	}

	bindings, err := ParseFile(path)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}
	if len(bindings) != 3 {
		t.Fatalf("expected 3 bindings, got %d", len(bindings))
	}
	if bindings[0].ActionType != ActionMPV {
		t.Fatalf("expected ActionMPV, got %v", bindings[0].ActionType)
	}

	// Add one of each other action type and round-trip
	bindings = append(bindings,
		Binding{
			Prog:   "irexec",
			Button: "KEY_UP",
			Config: BuildConfig(ActionKeyPress, "Up"),
		},
		Binding{
			Prog:   "irexec",
			Button: "KEY_HOME",
			Config: BuildConfig(ActionLaunchApp, "vlc"),
		},
		Binding{
			Prog:   "irexec",
			Button: "KEY_POWER",
			Config: BuildConfig(ActionBashScript, "/home/pi/scripts/sleep.sh"),
		},
	)

	if err := WriteFile(path, bindings); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	reloaded, err := ParseFile(path)
	if err != nil {
		t.Fatalf("reload failed: %v", err)
	}
	if len(reloaded) != 6 {
		t.Fatalf("expected 6 bindings, got %d", len(reloaded))
	}
	if reloaded[3].ActionType != ActionKeyPress || reloaded[3].ActionValue != "Up" {
		t.Fatalf("unexpected key press detection: %+v", reloaded[3])
	}
	if reloaded[4].ActionType != ActionLaunchApp || reloaded[4].ActionValue != "vlc" {
		t.Fatalf("unexpected launch app detection: %+v", reloaded[4])
	}
	if reloaded[5].ActionType != ActionBashScript || reloaded[5].ActionValue != "/home/pi/scripts/sleep.sh" {
		t.Fatalf("unexpected script detection: %+v", reloaded[5])
	}

	customSocket := Binding{
		Prog:   "irexec",
		Button: "KEY_EXIT",
		Config: MPVCommand("/run/user/1000/mpvsocket", `{"command": ["quit"] }`),
	}
	customSocket.ActionType, customSocket.ActionValue = DetectAction(customSocket.Config)
	if got := customSocket.Summary(); got != "MPV: Quit / Exit mpv" {
		t.Fatalf("expected MPV: Quit / Exit mpv for custom socket, got %q", got)
	}
}
