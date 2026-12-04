package ui

import (
	"context"
	"fmt"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"lircsmith/internal/lircd"
	"lircsmith/internal/lircrc"
)

func (a *App) buildRemotesView() fyne.CanvasObject {
	selectedRemoteIdx := -1
	selectedBtnIdx := -1

	remoteTitle := widget.NewLabelWithStyle("Select a remote", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})

	buttonList := widget.NewList(
		func() int {
			if selectedRemoteIdx < 0 || selectedRemoteIdx >= len(a.remotes) {
				return 0
			}
			return len(a.remotes[selectedRemoteIdx].Codes)
		},
		func() fyne.CanvasObject {
			nameLbl := widget.NewLabel("KEY_RIGHT")
			nameLbl.TextStyle = fyne.TextStyle{Bold: true}
			codeLbl := widget.NewLabel("0x406E")
			actLbl := widget.NewLabel("MPV: Seek Forward +10s")
			return container.NewGridWithColumns(3, nameLbl, codeLbl, actLbl)
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			if selectedRemoteIdx < 0 || selectedRemoteIdx >= len(a.remotes) {
				return
			}
			r := a.remotes[selectedRemoteIdx]
			if id < 0 || id >= len(r.Codes) {
				return
			}
			c := r.Codes[id]
			act := "No action"
			if b := a.findBindingForButton(r.Name, c.Name); b != nil {
				act = b.Summary()
			}

			grid := obj.(*fyne.Container)
			grid.Objects[0].(*widget.Label).SetText(c.Name)
			grid.Objects[1].(*widget.Label).SetText(c.Code)
			grid.Objects[2].(*widget.Label).SetText(act)
		},
	)
	buttonList.OnSelected = func(id widget.ListItemID) {
		selectedBtnIdx = id
	}

	remoteList := widget.NewList(
		func() int { return len(a.remotes) },
		func() fyne.CanvasObject {
			nameLbl := widget.NewLabel("sharp")
			nameLbl.TextStyle = fyne.TextStyle{Bold: true}
			countLbl := widget.NewLabel("5 keys")
			return container.NewBorder(nil, nil, nameLbl, countLbl)
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			if id < 0 || id >= len(a.remotes) {
				return
			}
			r := a.remotes[id]
			border := obj.(*fyne.Container)
			border.Objects[0].(*widget.Label).SetText(r.Name)
			border.Objects[1].(*widget.Label).SetText(fmt.Sprintf("%d keys", len(r.Codes)))
		},
	)
	remoteList.OnSelected = func(id widget.ListItemID) {
		selectedRemoteIdx = id
		selectedBtnIdx = -1
		buttonList.UnselectAll()
		if id >= 0 && id < len(a.remotes) {
			r := a.remotes[id]
			remoteTitle.SetText(fmt.Sprintf("%s  (%s)", r.Name, filepath.Base(r.FilePath)))
		}
		buttonList.Refresh()
	}

	if len(a.remotes) > 0 {
		remoteList.Select(0)
	}

	a.onReload = append(a.onReload, func() {
		if selectedRemoteIdx >= len(a.remotes) {
			selectedRemoteIdx = -1
			selectedBtnIdx = -1
			remoteTitle.SetText("Select a remote")
		}
		if selectedRemoteIdx < 0 && len(a.remotes) > 0 {
			remoteList.Select(0)
		}
		remoteList.Refresh()
		buttonList.Refresh()
	})

	saveSelectedRemote := func() {
		if selectedRemoteIdx < 0 || selectedRemoteIdx >= len(a.remotes) {
			return
		}
		r := a.remotes[selectedRemoteIdx]
		savedPath, err := lircd.SaveRemote(a.cfg.LircdDir, r)
		if err != nil {
			dialog.ShowError(err, a.win)
			return
		}
		a.remotes[selectedRemoteIdx].FilePath = savedPath
		a.applyChanges(true)
	}

	recordKeyBtn := widget.NewButtonWithIcon("Record", theme.MediaRecordIcon(), func() {
		if selectedRemoteIdx < 0 || selectedRemoteIdx >= len(a.remotes) {
			dialog.ShowInformation("Select Remote", "Select a remote first.", a.win)
			return
		}
		r := a.remotes[selectedRemoteIdx]
		a.showIrrecordDialog(&r)
	})
	recordKeyBtn.Importance = widget.LowImportance

	addBtn := widget.NewButtonWithIcon("Add Key", theme.ContentAddIcon(), func() {
		if selectedRemoteIdx < 0 || selectedRemoteIdx >= len(a.remotes) {
			dialog.ShowInformation("Select Remote", "Select a remote first.", a.win)
			return
		}
		r := a.remotes[selectedRemoteIdx]
		a.showAssignDialog(r.Name, "", "")
	})
	addBtn.Importance = widget.HighImportance

	bindBtn := widget.NewButtonWithIcon("Bind / Edit", theme.DocumentCreateIcon(), func() {
		if selectedRemoteIdx < 0 || selectedBtnIdx < 0 {
			dialog.ShowInformation("Select a Key", "Select a key from the list first.", a.win)
			return
		}
		r := a.remotes[selectedRemoteIdx]
		c := r.Codes[selectedBtnIdx]
		a.showAssignDialog(r.Name, c.Name, c.Code)
	})

	testBtn := widget.NewButtonWithIcon("Test", theme.MediaPlayIcon(), func() {
		if selectedRemoteIdx < 0 || selectedBtnIdx < 0 {
			return
		}
		r := a.remotes[selectedRemoteIdx]
		c := r.Codes[selectedBtnIdx]
		b := a.findBindingForButton(r.Name, c.Name)
		if b == nil {
			dialog.ShowInformation("No Action", "This key has no action bound yet.", a.win)
			return
		}
		out, err := a.backend.RunCommand(b.Config)
		if err != nil {
			dialog.ShowError(fmt.Errorf("%v\n%s", err, out), a.win)
			return
		}
		if out == "" {
			out = "Command executed."
		}
		dialog.ShowInformation("Test Result", out, a.win)
	})

	deleteBtn := widget.NewButtonWithIcon("Delete", theme.DeleteIcon(), func() {
		if selectedRemoteIdx < 0 || selectedBtnIdx < 0 {
			return
		}
		r := a.remotes[selectedRemoteIdx]
		codes := r.Codes
		if selectedBtnIdx >= len(codes) {
			return
		}
		btnName := codes[selectedBtnIdx].Name
		a.remotes[selectedRemoteIdx].Codes = append(codes[:selectedBtnIdx], codes[selectedBtnIdx+1:]...)
		selectedBtnIdx = -1
		buttonList.UnselectAll()

		// Also remove any remote-specific binding for this key if present.
		if idx := a.findBindingIndex(r.Name, btnName); idx >= 0 && a.bindings[idx].Remote == r.Name {
			a.bindings = append(a.bindings[:idx], a.bindings[idx+1:]...)
			_ = lircrc.WriteFile(a.cfg.LircrcPath, a.bindings)
		}
		saveSelectedRemote()
	})

	addRemoteBtn := widget.NewButtonWithIcon("Add Remote", theme.ContentAddIcon(), func() {
		a.showIrrecordDialog(nil)
	})
	addRemoteBtn.Importance = widget.HighImportance

	removeRemoteBtn := widget.NewButtonWithIcon("Remove", theme.DeleteIcon(), func() {
		if selectedRemoteIdx < 0 || selectedRemoteIdx >= len(a.remotes) {
			dialog.ShowInformation("Select Remote", "Select a remote to remove first.", a.win)
			return
		}
		r := a.remotes[selectedRemoteIdx]
		dialog.ShowConfirm("Remove Remote",
			fmt.Sprintf("Remove remote %q from %s?", r.Name, filepath.Base(r.FilePath)),
			func(ok bool) {
				if !ok {
					return
				}
				if err := lircd.DeleteRemote(r); err != nil {
					dialog.ShowError(err, a.win)
					return
				}

				filtered := a.bindings[:0]
				removedBinding := false
				for _, b := range a.bindings {
					if b.Remote == r.Name {
						removedBinding = true
						continue
					}
					filtered = append(filtered, b)
				}
				if removedBinding {
					a.bindings = filtered
					if err := lircrc.WriteFile(a.cfg.LircrcPath, a.bindings); err != nil {
						dialog.ShowError(err, a.win)
					}
				}

				selectedRemoteIdx = -1
				selectedBtnIdx = -1
				remoteTitle.SetText("Select a remote")
				remoteList.UnselectAll()
				buttonList.UnselectAll()
				a.applyChanges(true)
			}, a.win)
	})
	removeRemoteBtn.Importance = widget.LowImportance

	leftHeader := container.NewBorder(
		nil, nil,
		widget.NewLabelWithStyle("Remotes", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		container.NewHBox(addRemoteBtn, removeRemoteBtn),
	)
	leftPane := container.NewPadded(container.NewBorder(leftHeader, nil, nil, nil, remoteList))

	colHeader := container.NewGridWithColumns(3,
		widget.NewLabelWithStyle("Button", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewLabelWithStyle("Hex Code", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewLabelWithStyle("Action", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
	)
	rightHeader := container.NewVBox(
		container.NewBorder(
			nil, nil,
			remoteTitle,
			container.NewHBox(addBtn, recordKeyBtn, bindBtn, testBtn, deleteBtn),
		),
		widget.NewSeparator(),
		colHeader,
	)
	rightFooter := widget.NewLabel(fmt.Sprintf("Remotes: %s   ·   Bindings: %s", a.cfg.LircdDir, a.cfg.LircrcPath))
	rightPane := container.NewPadded(container.NewBorder(rightHeader, rightFooter, nil, nil, buttonList))

	split := container.NewHSplit(leftPane, rightPane)
	split.SetOffset(0.28)
	return split
}

func (a *App) showIrrecordDialog(existing *lircd.Remote) {
	isUpdate := existing != nil

	var cancel context.CancelFunc
	var sendFn func(string) error
	var resumeMon bool

	term := newIrrecordTerminal(func(input string) {
		if sendFn != nil {
			_ = sendFn(input)
		}
	})
	if isUpdate {
		term.SetText("Click Start Recording Key, then click here and type directly into the terminal.\n")
	} else {
		term.SetText("Click Start irrecord, then click here and follow the prompts (irrecord will ask for the remote name).\n")
	}

	startLabel := "Start irrecord"
	if isUpdate {
		startLabel = "Start Recording Key"
	}
	startBtn := widget.NewButtonWithIcon(startLabel, theme.MediaRecordIcon(), func() {
		if cancel != nil {
			cancel()
		}
		if !resumeMon && a.pauseMonitor != nil {
			resumeMon = a.pauseMonitor()
		}
		var ctx context.Context
		ctx, cancel = context.WithCancel(context.Background())

		var (
			outCh <-chan string
			send  func(string) error
			err   error
		)
		if isUpdate {
			outCh, send, err = a.backend.RunIrrecordUpdate(ctx, existing.FilePath)
		} else {
			outCh, send, err = a.backend.RunIrrecord(ctx, "")
		}
		if err != nil {
			cancel()
			if resumeMon && a.resumeMonitor != nil {
				a.resumeMonitor()
				resumeMon = false
			}
			dialog.ShowError(err, a.win)
			return
		}
		sendFn = send
		if isUpdate {
			term.SetText("Started -> " + existing.FilePath + "\n")
		} else {
			term.SetText("Started in " + a.cfg.LircdDir + "\n")
		}
		a.win.Canvas().Focus(term)

		go func() {
			for chunk := range outCh {
				term.AppendOutput(chunk)
			}
			a.reloadData()
			a.refreshStatusBar()
		}()
	})
	startBtn.Importance = widget.HighImportance

	var header fyne.CanvasObject
	if isUpdate {
		header = container.NewBorder(nil, nil, widget.NewLabel("Remote: "+existing.Name), startBtn)
	} else {
		header = container.NewBorder(nil, nil, widget.NewLabel("Output dir: "+a.cfg.LircdDir), startBtn)
	}

	hint := widget.NewLabel("Interactive terminal: click inside and type directly (Enter, button names, Ctrl+C).")

	content := container.NewBorder(
		header,
		hint,
		nil, nil,
		term,
	)

	title := "Add Remote (irrecord)"
	if isUpdate {
		title = "Record Key for " + existing.Name + " (irrecord -u)"
	}
	d := dialog.NewCustom(title, "Close", content, a.win)
	d.Resize(fyne.NewSize(840, 560))
	d.SetOnClosed(func() {
		if cancel != nil {
			cancel()
		}
		if resumeMon && a.resumeMonitor != nil {
			a.resumeMonitor()
			resumeMon = false
		}
		a.reloadData()
		a.refreshStatusBar()
	})
	d.Show()
}

func (a *App) showRawActionChooser() {
	if len(a.remotes) == 0 {
		a.showIrrecordDialog(nil)
		return
	}

	names := make([]string, len(a.remotes))
	for i, r := range a.remotes {
		names[i] = r.Name
	}
	remoteSelect := widget.NewSelect(names, nil)
	remoteSelect.SetSelectedIndex(0)

	var d dialog.Dialog
	addToExistingBtn := widget.NewButtonWithIcon("Capture Key for Selected Remote", theme.MediaRecordIcon(), func() {
		if d != nil {
			d.Hide()
		}
		a.showAssignDialog(remoteSelect.Selected, "", "")
	})
	addToExistingBtn.Importance = widget.HighImportance

	newRemoteBtn := widget.NewButtonWithIcon("Record Brand-New Remote (irrecord)", theme.ContentAddIcon(), func() {
		if d != nil {
			d.Hide()
		}
		a.showIrrecordDialog(nil)
	})

	d = dialog.NewCustom("Unrecognized IR Signal", "Cancel",
		container.NewVBox(
			widget.NewLabel("Add this button to an existing remote, or record a new remote:"),
			remoteSelect,
			addToExistingBtn,
			widget.NewSeparator(),
			newRemoteBtn,
		), a.win)
	d.Resize(fyne.NewSize(520, 290))
	d.Show()
}
