package ui

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"lircsmith/internal/lircrc"
)

func (a *App) buildBindingsView() fyne.CanvasObject {
	selectedIdx := -1

	list := widget.NewList(
		func() int { return len(a.bindings) },
		func() fyne.CanvasObject {
			btnLbl := widget.NewLabel("KEY_RIGHT")
			btnLbl.TextStyle = fyne.TextStyle{Bold: true}
			remLbl := widget.NewLabel("[any]")
			actLbl := widget.NewLabel("MPV: Seek Forward +10s")
			return container.NewBorder(nil, nil, container.NewHBox(btnLbl, remLbl), actLbl)
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			if id < 0 || id >= len(a.bindings) {
				return
			}
			b := a.bindings[id]
			remote := "any"
			if b.Remote != "" {
				remote = b.Remote
			}
			border := obj.(*fyne.Container)
			left := border.Objects[0].(*fyne.Container)
			actLbl := border.Objects[1].(*widget.Label)

			left.Objects[0].(*widget.Label).SetText(b.Button)
			left.Objects[1].(*widget.Label).SetText("[" + remote + "]")
			actLbl.SetText(b.Summary())
		},
	)
	list.OnSelected = func(id widget.ListItemID) {
		selectedIdx = id
	}

	a.onReload = append(a.onReload, func() {
		list.Refresh()
	})

	saveBindings := func() {
		if err := lircrc.WriteFile(a.cfg.LircrcPath, a.bindings); err != nil {
			dialog.ShowError(err, a.win)
			return
		}
		a.reloadData()
	}

	addBtn := widget.NewButtonWithIcon("Add Binding", theme.ContentAddIcon(), func() {
		a.showBindingDialog(nil, func(b lircrc.Binding) {
			a.bindings = append(a.bindings, b)
			saveBindings()
		})
	})
	addBtn.Importance = widget.HighImportance

	editBtn := widget.NewButtonWithIcon("Edit", theme.DocumentCreateIcon(), func() {
		if selectedIdx < 0 || selectedIdx >= len(a.bindings) {
			return
		}
		idx := selectedIdx
		existing := a.bindings[idx]
		a.showBindingDialog(&existing, func(b lircrc.Binding) {
			a.bindings[idx] = b
			saveBindings()
		})
	})

	deleteBtn := widget.NewButtonWithIcon("Delete", theme.DeleteIcon(), func() {
		if selectedIdx < 0 || selectedIdx >= len(a.bindings) {
			return
		}
		a.bindings = append(a.bindings[:selectedIdx], a.bindings[selectedIdx+1:]...)
		selectedIdx = -1
		list.UnselectAll()
		saveBindings()
	})

	testBtn := widget.NewButtonWithIcon("Test", theme.MediaPlayIcon(), func() {
		if selectedIdx < 0 || selectedIdx >= len(a.bindings) {
			return
		}
		out, err := a.backend.RunCommand(a.bindings[selectedIdx].Config)
		if err != nil {
			dialog.ShowError(fmt.Errorf("%v\n%s", err, out), a.win)
			return
		}
		if out == "" {
			out = "Command executed."
		}
		dialog.ShowInformation("Test Result", out, a.win)
	})

	pathLabel := widget.NewLabel(a.cfg.LircrcPath)

	toolbar := container.NewBorder(
		nil, nil,
		container.NewHBox(addBtn, editBtn, deleteBtn, testBtn),
		pathLabel,
	)

	return container.NewBorder(toolbar, nil, nil, nil, list)
}

func (a *App) showBindingDialog(existing *lircrc.Binding, onSave func(lircrc.Binding)) {
	var buttonOptions []string
	seen := make(map[string]bool)
	for _, r := range a.remotes {
		for _, c := range r.Codes {
			if !seen[c.Name] {
				seen[c.Name] = true
				buttonOptions = append(buttonOptions, c.Name)
			}
		}
	}

	buttonEntry := widget.NewSelectEntry(buttonOptions)
	buttonEntry.SetPlaceHolder("e.g. KEY_RIGHT")

	remoteEntry := widget.NewEntry()
	remoteEntry.SetPlaceHolder("Optional (leave blank for any remote)")

	actionTypes := []string{
		string(lircrc.ActionMPV),
		string(lircrc.ActionKeyPress),
		string(lircrc.ActionLaunchApp),
		string(lircrc.ActionBashCommand),
		string(lircrc.ActionBashScript),
	}

	presets := lircrc.MPVPresets(a.cfg.MpvSocket)
	presetLabels := make([]string, len(presets))
	for i, p := range presets {
		presetLabels[i] = p.Label
	}
	mpvSelect := widget.NewSelect(presetLabels, nil)
	mpvSelect.SetSelectedIndex(0)

	valueEntry := widget.NewMultiLineEntry()
	valueEntry.SetMinRowsVisible(3)
	valueEntry.SetPlaceHolder("Key name (e.g. Right), program (e.g. vlc), bash command, or script path")

	actionSelect := widget.NewSelect(actionTypes, func(selected string) {
		if selected == string(lircrc.ActionMPV) {
			mpvSelect.Show()
			valueEntry.Hide()
		} else {
			mpvSelect.Hide()
			valueEntry.Show()
		}
	})

	if existing != nil {
		buttonEntry.SetText(existing.Button)
		remoteEntry.SetText(existing.Remote)
		if existing.ActionType != "" {
			actionSelect.SetSelected(string(existing.ActionType))
		} else {
			actionSelect.SetSelected(string(lircrc.ActionMPV))
		}
		valueEntry.SetText(existing.ActionValue)
		for _, p := range presets {
			if p.Command == strings.TrimSpace(existing.Config) {
				mpvSelect.SetSelected(p.Label)
				break
			}
		}
	} else {
		actionSelect.SetSelected(string(lircrc.ActionMPV))
	}

	items := []*widget.FormItem{
		widget.NewFormItem("Button", buttonEntry),
		widget.NewFormItem("Remote", remoteEntry),
		widget.NewFormItem("Action Type", actionSelect),
		widget.NewFormItem("Command", container.NewVBox(mpvSelect, valueEntry)),
	}

	title := "Add Action Binding"
	if existing != nil && existing.Config != "" {
		title = "Edit Action Binding"
	}

	d := dialog.NewForm(title, "Save", "Cancel", items, func(ok bool) {
		if !ok {
			return
		}
		btn := strings.TrimSpace(buttonEntry.Text)
		if btn == "" {
			return
		}
		at := lircrc.ActionType(actionSelect.Selected)
		var cfgStr string
		if at == lircrc.ActionMPV {
			for _, p := range presets {
				if p.Label == mpvSelect.Selected {
					cfgStr = p.Command
					break
				}
			}
		} else {
			cfgStr = lircrc.BuildConfig(at, valueEntry.Text)
		}
		if cfgStr == "" {
			return
		}

		b := lircrc.Binding{
			Prog:   "irexec",
			Remote: strings.TrimSpace(remoteEntry.Text),
			Button: btn,
			Config: cfgStr,
		}
		b.ActionType, b.ActionValue = lircrc.DetectAction(b.Config)
		onSave(b)
	}, a.win)
	d.Resize(fyne.NewSize(560, 380))
	d.Show()
}
