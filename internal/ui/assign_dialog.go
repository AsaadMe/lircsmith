package ui

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"lircsmith/internal/lircd"
	"lircsmith/internal/lircrc"
)

const actionNone = "None (no action)"

// showAssignDialog lets the user assign/edit a button name + hex code on a remote
// AND optionally attach or update its ~/.lircrc action binding in one place.
// When presetRemote is non-empty (e.g. from the Remotes panel), the remote selector is omitted.
func (a *App) showAssignDialog(presetRemote, presetButton, presetCode string) {
	remoteKnown := presetRemote != ""
	remoteNames := make([]string, len(a.remotes))
	for i, r := range a.remotes {
		remoteNames[i] = r.Name
	}

	remoteSelect := widget.NewSelectEntry(remoteNames)
	remoteSelect.SetPlaceHolder("e.g. sharp")
	if remoteKnown {
		remoteSelect.SetText(presetRemote)
	} else if len(remoteNames) > 0 {
		remoteSelect.SetText(remoteNames[0])
	}

	buttonEntry := widget.NewEntry()
	buttonEntry.SetPlaceHolder("e.g. KEY_RIGHT")
	buttonEntry.SetText(presetButton)

	codeEntry := widget.NewEntry()
	codeEntry.SetPlaceHolder("e.g. 0x406E (optional if already in remote)")
	codeEntry.SetText(presetCode)

	actionTypes := []string{
		actionNone,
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
	valueEntry.SetMinRowsVisible(2)
	valueEntry.SetPlaceHolder("Key name (e.g. Right), program (e.g. vlc), bash command, or script path")

	actionSelect := widget.NewSelect(actionTypes, func(selected string) {
		switch selected {
		case actionNone:
			mpvSelect.Hide()
			valueEntry.Hide()
		case string(lircrc.ActionMPV):
			mpvSelect.Show()
			valueEntry.Hide()
		default:
			mpvSelect.Hide()
			valueEntry.Show()
		}
	})

	if existing := a.findBindingForButton(presetRemote, presetButton); existing != nil {
		actionSelect.SetSelected(string(existing.ActionType))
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

	var items []*widget.FormItem
	if !remoteKnown {
		items = append(items, widget.NewFormItem("Remote", remoteSelect))
	}
	items = append(items,
		widget.NewFormItem("Button Name", buttonEntry),
		widget.NewFormItem("Hex Code", codeEntry),
		widget.NewFormItem("Action Type", actionSelect),
		widget.NewFormItem("Action", container.NewVBox(mpvSelect, valueEntry)),
	)

	title := "Assign Button & Action"
	if remoteKnown && presetButton != "" {
		title = "Edit " + presetButton + " (" + presetRemote + ")"
	} else if remoteKnown {
		title = "Add Key to " + presetRemote
	}

	d := dialog.NewForm(title, "Save", "Cancel", items, func(ok bool) {
		if !ok {
			return
		}
		remName := strings.TrimSpace(remoteSelect.Text)
		btnName := strings.TrimSpace(buttonEntry.Text)
		hexCode := strings.TrimSpace(codeEntry.Text)
		if btnName == "" {
			return
		}

		// 1. Save button to remote .lircd.conf if remote & hex code are provided.
		if remName != "" && hexCode != "" {
			a.upsertRemoteButton(remName, btnName, hexCode)
		}

		// 2. Save or remove action binding in ~/.lircrc.
		at := actionSelect.Selected
		existingIdx := a.findBindingIndex(remName, btnName)
		if at == actionNone {
			if existingIdx >= 0 {
				a.bindings = append(a.bindings[:existingIdx], a.bindings[existingIdx+1:]...)
				if err := lircrc.WriteFile(a.cfg.LircrcPath, a.bindings); err != nil {
					dialog.ShowError(err, a.win)
					return
				}
			}
			a.reloadData()
			return
		}

		var cfgStr string
		if at == string(lircrc.ActionMPV) {
			for _, p := range presets {
				if p.Label == mpvSelect.Selected {
					cfgStr = p.Command
					break
				}
			}
		} else {
			cfgStr = lircrc.BuildConfig(lircrc.ActionType(at), valueEntry.Text)
		}
		if cfgStr == "" {
			a.reloadData()
			return
		}

		b := lircrc.Binding{
			Prog:   "irexec",
			Remote: remName,
			Button: btnName,
			Config: cfgStr,
		}
		b.ActionType, b.ActionValue = lircrc.DetectAction(b.Config)

		if existingIdx >= 0 {
			a.bindings[existingIdx] = b
		} else {
			a.bindings = append(a.bindings, b)
		}
		if err := lircrc.WriteFile(a.cfg.LircrcPath, a.bindings); err != nil {
			dialog.ShowError(err, a.win)
			return
		}
		a.reloadData()
	}, a.win)
	d.Resize(fyne.NewSize(580, 420))
	d.Show()
}

func (a *App) upsertRemoteButton(remoteName, buttonName, hexCode string) {
	var target *lircd.Remote
	for i := range a.remotes {
		if a.remotes[i].Name == remoteName {
			target = &a.remotes[i]
			break
		}
	}
	if target == nil {
		newRemote := lircd.Remote{
			Name: remoteName,
			Attributes: []lircd.HeaderAttr{
				{Key: "bits", Value: "16"},
				{Key: "flags", Value: "SPACE_ENC|CONST_LENGTH"},
				{Key: "frequency", Value: "38000"},
			},
			Codes: []lircd.ButtonCode{{Name: buttonName, Code: hexCode}},
		}
		if _, err := lircd.SaveRemote(a.cfg.LircdDir, newRemote); err != nil {
			dialog.ShowError(err, a.win)
		}
		return
	}

	if _, existing := target.FindButton(buttonName); existing != nil {
		existing.Code = hexCode
	} else {
		target.Codes = append(target.Codes, lircd.ButtonCode{Name: buttonName, Code: hexCode})
	}
	if _, err := lircd.SaveRemote(a.cfg.LircdDir, *target); err != nil {
		dialog.ShowError(err, a.win)
	}
}
