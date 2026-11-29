package main

import (
	"flag"
	"os"

	"fyne.io/fyne/v2/app"

	"lircsmith/internal/backend"
	"lircsmith/internal/config"
	"lircsmith/internal/ui"
)

func main() {
	cfg := config.DefaultConfig()

	flag.StringVar(&cfg.LircdDir, "lircd-dir", cfg.LircdDir, "Directory containing *.lircd.conf files")
	flag.StringVar(&cfg.LircrcPath, "lircrc", cfg.LircrcPath, "Path to ~/.lircrc file")
	flag.StringVar(&cfg.Device, "device", cfg.Device, "LIRC kernel device (e.g. /dev/lirc0)")
	flag.StringVar(&cfg.MpvSocket, "mpv-socket", cfg.MpvSocket, "MPV IPC socket path")
	flag.BoolVar(&cfg.MockMode, "mock", false, "Run in mock mode without IR hardware")
	flag.Parse()

	var be backend.Backend
	if cfg.MockMode {
		be = backend.NewMock()
	} else if _, err := os.Stat(cfg.Device); os.IsNotExist(err) {
		// Automatically fall back to mock mode when /dev/lirc0 is absent (e.g. VM).
		be = backend.NewMock()
	} else {
		be = backend.NewReal(cfg)
	}

	fyneApp := app.NewWithID("com.lircsmith.app")
	ui.Run(fyneApp, cfg, be)
}
