package ui

import (
	"fmt"
	"image/color"
	"net/url"
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"lircsmith/internal/backend"
	"lircsmith/internal/config"
	"lircsmith/internal/lircd"
	"lircsmith/internal/lircrc"
)

// App holds shared state and views for the lircsmith GUI.
type App struct {
	fyneApp  fyne.App
	win      fyne.Window
	cfg      config.Config
	backend  backend.Backend
	remotes  []lircd.Remote
	bindings []lircrc.Binding

	tabs          *container.AppTabs
	statusLabel   *widget.Label
	onReload      []func()
	pauseMonitor  func() bool
	resumeMonitor func()
}

// Run initializes and displays the lircsmith GUI.
func Run(fyneApp fyne.App, cfg config.Config, be backend.Backend) {
	fyneApp.Settings().SetTheme(&TVTheme{})
	win := fyneApp.NewWindow("Lircsmith")
	win.Resize(fyne.NewSize(1240, 780))

	app := &App{
		fyneApp: fyneApp,
		win:     win,
		cfg:     cfg,
		backend: be,
	}
	app.reloadData()

	title := canvas.NewText("Lircsmith", color.NRGBA{R: 248, G: 250, B: 252, A: 255})
	title.TextSize = 24
	title.TextStyle = fyne.TextStyle{Bold: true}

	app.statusLabel = widget.NewLabel("")
	app.refreshStatusBar()

	restartLircdBtn := widget.NewButtonWithIcon("Restart lircd", theme.ViewRefreshIcon(), func() {
		if err := app.backend.RestartService("lircd"); err != nil {
			dialog.ShowError(err, win)
		} else {
			dialog.ShowInformation("Restarted", "lircd service restarted.", win)
		}
		app.refreshStatusBar()
	})
	restartLircdBtn.Importance = widget.LowImportance

	restartIrexecBtn := widget.NewButtonWithIcon("Restart irexec", theme.ViewRefreshIcon(), func() {
		if err := app.backend.RestartService("irexec"); err != nil {
			dialog.ShowError(err, win)
		} else {
			dialog.ShowInformation("Restarted", "irexec service restarted.", win)
		}
		app.refreshStatusBar()
	})
	restartIrexecBtn.Importance = widget.LowImportance

	aboutBtn := widget.NewButtonWithIcon("About", theme.InfoIcon(), func() {
		app.showAboutDialog()
	})
	aboutBtn.Importance = widget.LowImportance

	topBar := container.NewPadded(container.NewBorder(
		nil, nil,
		container.NewHBox(title, widget.NewSeparator(), app.statusLabel),
		container.NewHBox(restartLircdBtn, restartIrexecBtn, aboutBtn),
	))

	monitorTab := container.NewTabItemWithIcon("Monitor", theme.MediaPlayIcon(), container.NewPadded(app.buildMonitorView()))
	remotesTab := container.NewTabItemWithIcon("Remotes & Bindings", theme.SettingsIcon(), container.NewPadded(app.buildRemotesView()))

	app.tabs = container.NewAppTabs(monitorTab, remotesTab)

	root := container.NewBorder(
		container.NewVBox(topBar, widget.NewSeparator()),
		nil, nil, nil,
		app.tabs,
	)

	win.SetContent(root)
	win.ShowAndRun()
}

func (a *App) reloadData() {
	if remotes, err := lircd.LoadDir(a.cfg.LircdDir); err == nil {
		a.remotes = remotes
	}
	if bindings, err := lircrc.ParseFile(a.cfg.LircrcPath); err == nil {
		a.bindings = bindings
	}
	for _, fn := range a.onReload {
		fn()
	}
}

// applyChanges reloads data and restarts affected services automatically
// when running as root (or in mock mode) so edits take effect immediately.
func (a *App) applyChanges(restartLircd bool) {
	if a.backend.IsMock() || os.Geteuid() == 0 {
		if restartLircd {
			_ = a.backend.RestartService("lircd")
		} else {
			_ = a.backend.RestartService("irexec")
		}
	}
	a.reloadData()
	a.refreshStatusBar()
}

func (a *App) refreshStatusBar() {
	st := a.backend.GetStatus()
	mode := "Live · " + a.cfg.Device
	if st.IsMock {
		mode = "Mock Mode"
	}
	lircdState := "stopped"
	if st.LircdActive {
		lircdState = "active"
	}
	irexecState := "stopped"
	if st.IrexecActive {
		irexecState = "active"
	}
	a.statusLabel.SetText(fmt.Sprintf("%s  ·  lircd: %s  ·  irexec: %s",
		mode, lircdState, irexecState))
}

func (a *App) findBindingIndex(remote, button string) int {
	// Prefer exact remote+button match first, then global (empty remote) match.
	for i := range a.bindings {
		b := &a.bindings[i]
		if b.Button == button && remote != "" && b.Remote == remote {
			return i
		}
	}
	for i := range a.bindings {
		b := &a.bindings[i]
		if b.Button == button && (b.Remote == "" || remote == "") {
			return i
		}
	}
	return -1
}

func (a *App) findBindingForButton(remote, button string) *lircrc.Binding {
	if idx := a.findBindingIndex(remote, button); idx >= 0 {
		return &a.bindings[idx]
	}
	return nil
}

func (a *App) showAboutDialog() {
	heading := widget.NewLabelWithStyle("Lircsmith", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	desc := widget.NewLabel("A lightweight GUI for managing LIRC remotes, monitoring live IR signals, and configuring irexec button bindings.")
	desc.Wrapping = fyne.TextWrapWord

	licenseLbl := widget.NewLabel("License: MIT License (Copyright (c) 2026 Mehran Asaad)")

	repoURL, _ := url.Parse("https://github.com/AsaadMe/lircsmith")
	repoLink := widget.NewHyperlink("https://github.com/AsaadMe/lircsmith", repoURL)

	content := container.NewVBox(
		heading,
		desc,
		widget.NewSeparator(),
		licenseLbl,
		container.NewHBox(widget.NewLabel("Repository:"), repoLink),
	)

	d := dialog.NewCustom("About Lircsmith", "Close", content, a.win)
	d.Resize(fyne.NewSize(560, 260))
	d.Show()
}
