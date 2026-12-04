package config

import (
	"os"
	"os/user"
	"path/filepath"
)

// Config holds file paths and runtime options for lircsmith.
type Config struct {
	LircdDir   string
	LircrcPath string
	Device     string
	MpvSocket  string
	MockMode   bool
}

// DefaultConfig returns standard Linux LIRC paths, resolving the
// invoking desktop user's home directory when run under sudo.
func DefaultConfig() Config {
	home := resolveUserHome()
	return Config{
		LircdDir:   "/etc/lirc/lircd.conf.d",
		LircrcPath: filepath.Join(home, ".lircrc"),
		Device:     "/dev/lirc0",
		MpvSocket:  "/tmp/mpvsocket",
		MockMode:   false,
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
	if os.Geteuid() == 0 {
		return "/root"
	}
	return "."
}
