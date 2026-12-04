package lircrc

import (
	"fmt"
	"strings"
)

// ActionType categorizes what a .lircrc irexec binding does.
type ActionType string

const (
	ActionMPV         ActionType = "MPV Control"
	ActionKeyPress    ActionType = "Keyboard Key"
	ActionLaunchApp   ActionType = "Open Program"
	ActionBashCommand ActionType = "Bash Command"
	ActionBashScript  ActionType = "Bash Script"
)

// Binding represents a single begin ... end block in ~/.lircrc.
type Binding struct {
	Prog        string
	Remote      string
	Button      string
	Repeat      string
	Delay       string
	Config      string
	ExtraLines  []string
	ActionType  ActionType
	ActionValue string
}

// MPVPreset describes a common MPV IPC command.
type MPVPreset struct {
	Label   string
	Command string
}

// MPVCommand wraps a raw mpv JSON IPC command for .lircrc execution via socat.
func MPVCommand(socketPath, jsonCmd string) string {
	if socketPath == "" {
		socketPath = "/tmp/mpvsocket"
	}
	j := strings.TrimSpace(jsonCmd)
	if j == "" {
		return ""
	}
	if strings.Contains(j, "socat") {
		return j
	}
	return fmt.Sprintf(`if [ -e %s ]; then echo '%s' | socat - %s; fi`, socketPath, j, socketPath)
}

// ExtractMPVJSON extracts the JSON payload from a wrapped mpv socat command.
func ExtractMPVJSON(cfg string) string {
	const prefix = "echo '"
	idx := strings.Index(cfg, prefix)
	if idx < 0 {
		return strings.TrimSpace(cfg)
	}
	rest := cfg[idx+len(prefix):]
	end := strings.Index(rest, "' | socat")
	if end < 0 {
		return strings.TrimSpace(cfg)
	}
	return rest[:end]
}

// MPVPresets lists built-in MPV IPC commands using /tmp/mpvsocket.
func MPVPresets(socketPath string) []MPVPreset {
	mk := func(jsonCmd string) string {
		return MPVCommand(socketPath, jsonCmd)
	}
	return []MPVPreset{
		{Label: "Seek Forward +10s", Command: mk(`{"command": ["seek", 10] }`)},
		{Label: "Seek Backward -10s", Command: mk(`{"command": ["seek", -10] }`)},
		{Label: "Seek Forward +60s", Command: mk(`{"command": ["seek", 60] }`)},
		{Label: "Seek Backward -60s", Command: mk(`{"command": ["seek", -60] }`)},
		{Label: "Play / Pause", Command: mk(`{"command": ["cycle", "pause"] }`)},
		{Label: "Stop", Command: mk(`{"command": ["stop"] }`)},
		{Label: "Quit / Exit mpv", Command: mk(`{"command": ["quit"] }`)},
		{Label: "Fullscreen Toggle", Command: mk(`{"command": ["cycle", "fullscreen"] }`)},
		{Label: "Volume +5", Command: mk(`{"command": ["add", "volume", 5] }`)},
		{Label: "Volume -5", Command: mk(`{"command": ["add", "volume", -5] }`)},
		{Label: "Mute Toggle", Command: mk(`{"command": ["cycle", "mute"] }`)},
		{Label: "Next File", Command: mk(`{"command": ["playlist-next"] }`)},
		{Label: "Previous File", Command: mk(`{"command": ["playlist-prev"] }`)},
		{Label: "Next Subtitle", Command: mk(`{"command": ["cycle", "sub"] }`)},
		{Label: "Next Audio Track", Command: mk(`{"command": ["cycle", "audio"] }`)},
		{Label: "Speed +0.25x", Command: mk(`{"command": ["add", "speed", 0.25] }`)},
		{Label: "Speed -0.25x", Command: mk(`{"command": ["add", "speed", -0.25] }`)},
		{Label: "Speed Reset (1.0x)", Command: mk(`{"command": ["set", "speed", 1.0] }`)},
	}
}

// BuildConfig builds the .lircrc config= shell string for a given ActionType and value.
func BuildConfig(actionType ActionType, value string) string {
	v := strings.TrimSpace(value)
	switch actionType {
	case ActionKeyPress:
		if v == "" {
			return ""
		}
		// Allow user to pass full xdotool/ydotool command or just key name
		if strings.HasPrefix(v, "xdotool ") || strings.HasPrefix(v, "ydotool ") {
			return v
		}
		return "xdotool key " + v
	case ActionLaunchApp:
		if v == "" {
			return ""
		}
		return fmt.Sprintf("nohup %s >/dev/null 2>&1 &", v)
	case ActionBashScript:
		if v == "" {
			return ""
		}
		if strings.HasPrefix(v, "bash ") || strings.HasPrefix(v, "sh ") {
			return v
		}
		return fmt.Sprintf("bash %q", v)
	case ActionMPV:
		return MPVCommand("", v)
	case ActionBashCommand:
		return v
	default:
		return v
	}
}

// DetectAction infers a friendly ActionType and ActionValue from a raw config= line.
func DetectAction(cfg string) (ActionType, string) {
	c := strings.TrimSpace(cfg)
	switch {
	case strings.Contains(c, "/tmp/mpvsocket") || strings.Contains(c, "mpvsocket"):
		return ActionMPV, c
	case strings.HasPrefix(c, "xdotool key "):
		return ActionKeyPress, strings.TrimSpace(strings.TrimPrefix(c, "xdotool key "))
	case strings.HasPrefix(c, "ydotool key "):
		return ActionKeyPress, strings.TrimSpace(strings.TrimPrefix(c, "ydotool key "))
	case strings.HasPrefix(c, "nohup ") && strings.HasSuffix(c, ">/dev/null 2>&1 &"):
		inner := strings.TrimPrefix(c, "nohup ")
		inner = strings.TrimSuffix(inner, ">/dev/null 2>&1 &")
		return ActionLaunchApp, strings.TrimSpace(inner)
	case strings.HasPrefix(c, "bash ") || strings.HasSuffix(c, ".sh"):
		val := strings.TrimSpace(strings.TrimPrefix(c, "bash "))
		val = strings.Trim(val, `"'`)
		return ActionBashScript, val
	default:
		return ActionBashCommand, c
	}
}

// Summary returns a short human-readable description of the binding's action.
func (b Binding) Summary() string {
	switch b.ActionType {
	case ActionMPV:
		cfgTrimmed := strings.TrimSpace(b.Config)
		cfgJSON := ExtractMPVJSON(cfgTrimmed)
		for _, p := range MPVPresets("") {
			if p.Command == cfgTrimmed || (cfgJSON != "" && ExtractMPVJSON(p.Command) == cfgJSON) {
				return "MPV: " + p.Label
			}
		}
		return "MPV: Custom"
	case ActionKeyPress:
		return "Key: " + b.ActionValue
	case ActionLaunchApp:
		return "Open: " + b.ActionValue
	case ActionBashScript:
		return "Script: " + b.ActionValue
	default:
		if len(b.Config) > 40 {
			return "Bash: " + b.Config[:37] + "..."
		}
		return "Bash: " + b.Config
	}
}
