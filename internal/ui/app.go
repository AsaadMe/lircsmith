package ui

import (
	"fmt"
	"image/color"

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

	tabs        *container.AppTabs
	bindingsTab *container.TabItem
	statusLabel *widget.Label
	onReload    []func()
}

// Run initializes and displays the lircsmith GUI.
func Run(fyneApp fyne.App, cfg config.Config, be backend.Backend) {
	fyneApp.Settings().SetTheme(&TVTheme{})
	win := fyneApp.NewWindow("lircsmith")
	win.Resize(fyne.NewSize(1080, 680))

	app := &App{
		fyneApp: fyneApp,
		win:     win,
		cfg:     cfg,
		backend: be,
	}
	app.reloadData()

	title := canvas.NewText("lircsmith", color.NRGBA{R: 248, G: 250, B: 252, A: 255})
	title.TextSize = 20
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

	topBar := container.NewPadded(container.NewBorder(
		nil, nil,
		container.NewHBox(title, widget.NewSeparator(), app.statusLabel),
		container.NewHBox(restartLircdBtn, restartIrexecBtn),
	))

	monitorTab := container.NewTabItemWithIcon("Monitor", theme.MediaPlayIcon(), container.NewPadded(app.buildMonitorView()))
	remotesTab := container.NewTabItemWithIcon("Remotes", theme.SettingsIcon(), container.NewPadded(app.buildRemotesView()))
	app.bindingsTab = container.NewTabItemWithIcon("Bindings", theme.ConfirmIcon(), container.NewPadded(app.buildBindingsView()))

	app.tabs = container.NewAppTabs(monitorTab, remotesTab, app.bindingsTab)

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

func (a *App) findBindingForButton(remote, button string) *lircrc.Binding {
	for i := range a.bindings {
		b := &a.bindings[i]
		if b.Button == button && (b.Remote == "" || remote == "" || b.Remote == remote) {
			return b
		}
	}
	return nil
}

func (a *App) openBindingFor(remote, button string) {
	if a.tabs != nil && a.bindingsTab != nil {
		a.tabs.Select(a.bindingsTab)
	}
	preset := &lircrc.Binding{
		Prog:       "irexec",
		Remote:     remote,
		Button:     button,
		ActionType: lircrc.ActionMPV,
	}
	a.showBindingDialog(preset, func(b lircrc.Binding) {
		a.bindings = append(a.bindings, b)
		if err := lircrc.WriteFile(a.cfg.LircrcPath, a.bindings); err != nil {
			dialog.ShowError(err, a.win)
			return
		}
		a.reloadData()
	})
}
