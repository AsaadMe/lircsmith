package ui

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"lircsmith/internal/lircd"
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
			return container.NewBorder(nil, nil, nameLbl, actLbl, container.NewCenter(codeLbl))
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
			act := "unbound"
			if b := a.findBindingForButton(r.Name, c.Name); b != nil {
				act = b.Summary()
			}

			border := obj.(*fyne.Container)
			centerBox := border.Objects[0].(*fyne.Container)
			nameLbl := border.Objects[1].(*widget.Label)
			actLbl := border.Objects[2].(*widget.Label)

			nameLbl.SetText(c.Name)
			centerBox.Objects[0].(*widget.Label).SetText(c.Code)
			actLbl.SetText(act)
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

	a.onReload = append(a.onReload, func() {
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
		a.reloadData()
	}

	showButtonModal := func(title string, initName, initCode string, onSave func(name, code string)) {
		nameEntry := widget.NewEntry()
		nameEntry.SetPlaceHolder("e.g. KEY_VOLUMEUP")
		nameEntry.SetText(initName)
		codeEntry := widget.NewEntry()
		codeEntry.SetPlaceHolder("e.g. 0x401E")
		codeEntry.SetText(initCode)

		d := dialog.NewForm(title, "Save", "Cancel", []*widget.FormItem{
			widget.NewFormItem("Button Name", nameEntry),
			widget.NewFormItem("Hex Code", codeEntry),
		}, func(ok bool) {
			if !ok {
				return
			}
			n := strings.TrimSpace(nameEntry.Text)
			c := strings.TrimSpace(codeEntry.Text)
			if n != "" && c != "" {
				onSave(n, c)
			}
		}, a.win)
		d.Resize(fyne.NewSize(460, 220))
		d.Show()
	}

	addBtn := widget.NewButtonWithIcon("Add Button", theme.ContentAddIcon(), func() {
		if selectedRemoteIdx < 0 || selectedRemoteIdx >= len(a.remotes) {
			dialog.ShowInformation("Select Remote", "Please select a remote first.", a.win)
			return
		}
		showButtonModal("Add Button", "", "", func(name, code string) {
			a.remotes[selectedRemoteIdx].Codes = append(a.remotes[selectedRemoteIdx].Codes, lircd.ButtonCode{
				Name: name, Code: code,
			})
			saveSelectedRemote()
		})
	})

	editBtn := widget.NewButtonWithIcon("Edit", theme.DocumentCreateIcon(), func() {
		if selectedRemoteIdx < 0 || selectedBtnIdx < 0 {
			return
		}
		c := a.remotes[selectedRemoteIdx].Codes[selectedBtnIdx]
		showButtonModal("Edit Button", c.Name, c.Code, func(name, code string) {
			a.remotes[selectedRemoteIdx].Codes[selectedBtnIdx] = lircd.ButtonCode{
				Name: name, Code: code,
			}
			saveSelectedRemote()
		})
	})

	deleteBtn := widget.NewButtonWithIcon("Delete", theme.DeleteIcon(), func() {
		if selectedRemoteIdx < 0 || selectedBtnIdx < 0 {
			return
		}
		codes := a.remotes[selectedRemoteIdx].Codes
		if selectedBtnIdx >= len(codes) {
			return
		}
		a.remotes[selectedRemoteIdx].Codes = append(codes[:selectedBtnIdx], codes[selectedBtnIdx+1:]...)
		selectedBtnIdx = -1
		buttonList.UnselectAll()
		saveSelectedRemote()
	})

	newManualBtn := widget.NewButtonWithIcon("New", theme.DocumentCreateIcon(), func() {
		nameEntry := widget.NewEntry()
		nameEntry.SetPlaceHolder("e.g. samsung_tv")
		d := dialog.NewForm("New Remote", "Create", "Cancel", []*widget.FormItem{
			widget.NewFormItem("Remote Name", nameEntry),
		}, func(ok bool) {
			if !ok || strings.TrimSpace(nameEntry.Text) == "" {
				return
			}
			r := lircd.Remote{
				Name: strings.TrimSpace(nameEntry.Text),
				Attributes: []lircd.HeaderAttr{
					{Key: "bits", Value: "16"},
					{Key: "flags", Value: "SPACE_ENC|CONST_LENGTH"},
					{Key: "frequency", Value: "38000"},
				},
			}
			if _, err := lircd.SaveRemote(a.cfg.LircdDir, r); err != nil {
				dialog.ShowError(err, a.win)
				return
			}
			a.reloadData()
		}, a.win)
		d.Resize(fyne.NewSize(420, 180))
		d.Show()
	})

	recordBtn := widget.NewButtonWithIcon("Record", theme.MediaRecordIcon(), func() {
		a.showIrrecordDialog()
	})
	recordBtn.Importance = widget.HighImportance

	leftHeader := container.NewBorder(
		nil, nil,
		widget.NewLabelWithStyle("Remotes", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		container.NewHBox(recordBtn, newManualBtn),
	)
	leftPane := container.NewPadded(container.NewBorder(leftHeader, nil, nil, nil, remoteList))

	rightHeader := container.NewBorder(
		nil, nil,
		remoteTitle,
		container.NewHBox(addBtn, editBtn, deleteBtn),
	)
	rightPane := container.NewPadded(container.NewBorder(rightHeader, nil, nil, nil, buttonList))

	split := container.NewHSplit(leftPane, rightPane)
	split.SetOffset(0.30)
	return split
}

func (a *App) showIrrecordDialog() {
	nameEntry := widget.NewEntry()
	nameEntry.SetPlaceHolder("e.g. sharp")

	logBox := widget.NewMultiLineEntry()
	logBox.SetMinRowsVisible(10)
	logBox.Wrapping = fyne.TextWrapWord

	inputEntry := widget.NewEntry()
	inputEntry.SetPlaceHolder("Type button name (e.g. KEY_POWER) or click Enter")

	var cancel context.CancelFunc
	var sendFn func(string) error

	sendBtn := widget.NewButton("Send", func() {
		if sendFn != nil {
			_ = sendFn(inputEntry.Text)
			inputEntry.SetText("")
		}
	})
	enterBtn := widget.NewButton("Enter", func() {
		if sendFn != nil {
			_ = sendFn("")
		}
	})

	startBtn := widget.NewButtonWithIcon("Start irrecord", theme.MediaRecordIcon(), func() {
		name := strings.TrimSpace(nameEntry.Text)
		if name == "" {
			dialog.ShowInformation("Remote Name Required", "Enter a remote name before starting irrecord.", a.win)
			return
		}
		if cancel != nil {
			cancel()
		}
		var ctx context.Context
		ctx, cancel = context.WithCancel(context.Background())
		outPath := filepath.Join(a.cfg.LircdDir, name+".lircd.conf")

		outCh, send, err := a.backend.RunIrrecord(ctx, outPath)
		if err != nil {
			cancel()
			dialog.ShowError(err, a.win)
			return
		}
		sendFn = send
		logBox.SetText("Started irrecord -> " + outPath + "\n")

		go func() {
			for line := range outCh {
				logBox.SetText(logBox.Text + line + "\n")
				logBox.CursorRow = strings.Count(logBox.Text, "\n")
			}
			a.reloadData()
		}()
	})
	startBtn.Importance = widget.HighImportance

	content := container.NewBorder(
		container.NewBorder(nil, nil, widget.NewLabel("Remote Name:"), startBtn, nameEntry),
		container.NewBorder(nil, nil, nil, container.NewHBox(sendBtn, enterBtn), inputEntry),
		nil, nil,
		logBox,
	)

	d := dialog.NewCustom("Record Remote (irrecord)", "Close", content, a.win)
	d.Resize(fyne.NewSize(720, 480))
	d.SetOnClosed(func() {
		if cancel != nil {
			cancel()
		}
		a.reloadData()
	})
	d.Show()
}
