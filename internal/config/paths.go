package config

import (
	"os"
	"os/user"
	"path/filepath"
)

// Config holds file paths and runtime options for lircsmith.
type Config struct {
	LircdDir        string
	LircOptionsPath string
	LircrcPath      string
	Device          string
	MpvSocket       string
	MockMode        bool
}

// DefaultConfig returns standard Raspberry Pi LIRC paths, resolving the
// invoking desktop user's home directory when run under sudo.
func DefaultConfig() Config {
	home := resolveUserHome()
	return Config{
		LircdDir:        "/etc/lirc/lircd.conf.d",
		LircOptionsPath: "/etc/lirc/lirc_options.conf",
		LircrcPath:      filepath.Join(home, ".lircrc"),
		Device:          "/dev/lirc0",
		MpvSocket:       "/tmp/mpvsocket",
		MockMode:        false,
	}
}

func resolveUserHome() string {
	if sudoUser := os.Getenv("SUDO_USER"); sudoUser != "" && sudoUser != "root" {
		if u, err := user.Lookup(sudoUser); err == nil && u.HomeDir != "" {
			return u.HomeDir
		}
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return home
	}
	return "/home/pi"
}
