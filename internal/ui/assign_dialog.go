package ui

import (
	"context"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"lircsmith/internal/lircd"
	"lircsmith/internal/lircrc"
)

const (
	actionNone      = "None (no action)"
	mpvCustomOption = "Custom MPV IPC JSON..."
)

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
	presetLabels := make([]string, len(presets)+1)
	for i, p := range presets {
		presetLabels[i] = p.Label
	}
	presetLabels[len(presets)] = mpvCustomOption

	valueEntry := widget.NewMultiLineEntry()
	valueEntry.SetMinRowsVisible(2)
	valueEntry.SetPlaceHolder("Key name (e.g. Right), program (e.g. vlc), bash command, or script path")

	var actionSelect *widget.Select
	mpvSelect := widget.NewSelect(presetLabels, func(selected string) {
		if actionSelect != nil && actionSelect.Selected == string(lircrc.ActionMPV) {
			if selected == mpvCustomOption {
				valueEntry.SetPlaceHolder(`{"command": ["quit"]}  (any mpv JSON IPC command)`)
				valueEntry.Show()
			} else {
				valueEntry.Hide()
			}
		}
	})
	mpvSelect.SetSelectedIndex(0)

	actionSelect = widget.NewSelect(actionTypes, func(selected string) {
		switch selected {
		case actionNone:
			mpvSelect.Hide()
			valueEntry.Hide()
		case string(lircrc.ActionMPV):
			mpvSelect.Show()
			if mpvSelect.Selected == mpvCustomOption {
				valueEntry.SetPlaceHolder(`{"command": ["quit"]}  (any mpv JSON IPC command)`)
				valueEntry.Show()
			} else {
				valueEntry.Hide()
			}
		default:
			mpvSelect.Hide()
			valueEntry.SetPlaceHolder("Key name (e.g. Right), program (e.g. vlc), bash command, or script path")
			valueEntry.Show()
		}
	})

	if existing := a.findBindingForButton(presetRemote, presetButton); existing != nil {
		actionSelect.SetSelected(string(existing.ActionType))
		valueEntry.SetText(existing.ActionValue)
		if existing.ActionType == lircrc.ActionMPV {
			matched := false
			for _, p := range presets {
				if p.Command == strings.TrimSpace(existing.Config) {
					mpvSelect.SetSelected(p.Label)
					matched = true
					break
				}
			}
			if !matched {
				mpvSelect.SetSelected(mpvCustomOption)
				valueEntry.SetText(lircrc.ExtractMPVJSON(existing.Config))
				valueEntry.Show()
			}
		}
	} else {
		actionSelect.SetSelected(string(lircrc.ActionMPV))
	}

	var items []*widget.FormItem
	var captureCancel context.CancelFunc
	var resumeMon bool

	// When adding a brand-new key to an existing remote (no preset button/code),
	// automatically listen on mode2 and decode the pressed button's hex code.
	isCaptureMode := remoteKnown && presetButton == "" && presetCode == ""
	captureStatus := widget.NewLabel("")
	var simBtn *widget.Button

	if isCaptureMode {
		var targetRemote *lircd.Remote
		for i := range a.remotes {
			if a.remotes[i].Name == presetRemote {
				rCopy := a.remotes[i]
				targetRemote = &rCopy
				break
			}
		}

		if a.pauseMonitor != nil {
			resumeMon = a.pauseMonitor()
		}

		captureStatus.SetText("● Listening... Press the new key on your remote")
		ctx, cancel := context.WithCancel(context.Background())
		captureCancel = cancel

		if targetRemote != nil {
			if ch, err := a.backend.StreamRawBursts(ctx); err == nil {
				go func() {
					gotBurst := false
					for burst := range ch {
						gotBurst = true
						hexCode, decErr := lircd.DecodeBurst(*targetRemote, burst)
						if decErr != nil {
							captureStatus.SetText("Could not decode burst — press again, or type hex manually")
							continue
						}
						codeEntry.SetText(hexCode)
						captureStatus.SetText("✓ Detected " + hexCode + " — enter Button Name & Action, then Save")
					}
					if ctx.Err() == nil && !gotBurst {
						captureStatus.SetText("Live capture unavailable (device busy — enter hex manually)")
					}
				}()
			} else {
				captureStatus.SetText("Live capture unavailable (" + err.Error() + ") — enter hex manually")
			}
		}

		if a.backend.IsMock() {
			simBtn = widget.NewButton("Simulate Key Press (0x401E)", func() {
				// 15-bit sharp burst for 0x401E: 100 0000 0001 1110
				bits := "100000000011110"
				var lines []string
				for _, b := range bits {
					lines = append(lines, "pulse 253")
					if b == '1' {
						lines = append(lines, "space 1862")
					} else {
						lines = append(lines, "space 807")
					}
				}
				lines = append(lines, "pulse 253")
				a.backend.SimulateRawBurst(lines)
			})
		}

		if simBtn != nil {
			items = append(items, widget.NewFormItem("Capture", container.NewVBox(captureStatus, simBtn)))
		} else {
			items = append(items, widget.NewFormItem("Capture", captureStatus))
		}
	}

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
		if captureCancel != nil {
			captureCancel()
		}
		if resumeMon && a.resumeMonitor != nil {
			a.resumeMonitor()
		}
		if !ok {
			return
		}
		remName := strings.TrimSpace(remoteSelect.Text)
		btnName := strings.TrimSpace(buttonEntry.Text)
		hexCode := strings.TrimSpace(codeEntry.Text)
		if btnName == "" {
			return
		}

		// 1. Save or rename button in remote .lircd.conf if remote & hex code are provided.
		remoteChanged := false
		if remName != "" && hexCode != "" {
			a.upsertRemoteButton(remName, presetButton, btnName, hexCode)
			remoteChanged = true
		}

		// 2. Save, rename, or remove action binding in ~/.lircrc.
		at := actionSelect.Selected
		existingIdx := a.findBindingIndex(remName, btnName)
		oldIdx := -1
		if presetButton != "" && presetButton != btnName {
			oldIdx = a.findBindingIndex(presetRemote, presetButton)
			if oldIdx < 0 && remName != presetRemote {
				oldIdx = a.findBindingIndex(remName, presetButton)
			}
		}

		if at == actionNone {
			removeIdx := existingIdx
			if removeIdx < 0 {
				removeIdx = oldIdx
			}
			if removeIdx >= 0 {
				a.bindings = append(a.bindings[:removeIdx], a.bindings[removeIdx+1:]...)
				if err := lircrc.WriteFile(a.cfg.LircrcPath, a.bindings); err != nil {
					dialog.ShowError(err, a.win)
					return
				}
			}
			a.applyChanges(remoteChanged)
			return
		}

		var cfgStr string
		if at == string(lircrc.ActionMPV) {
			if mpvSelect.Selected == mpvCustomOption {
				cfgStr = lircrc.MPVCommand(a.cfg.MpvSocket, valueEntry.Text)
			} else {
				for _, p := range presets {
					if p.Label == mpvSelect.Selected {
						cfgStr = p.Command
						break
					}
				}
			}
		} else {
			cfgStr = lircrc.BuildConfig(lircrc.ActionType(at), valueEntry.Text)
		}
		if cfgStr == "" {
			a.applyChanges(remoteChanged)
			return
		}

		b := lircrc.Binding{
			Prog:   "irexec",
			Remote: remName,
			Button: btnName,
			Config: cfgStr,
		}
		targetIdx := existingIdx
		if targetIdx < 0 {
			targetIdx = oldIdx
		}
		if targetIdx >= 0 {
			prev := a.bindings[targetIdx]
			if prev.Prog != "" {
				b.Prog = prev.Prog
			}
			b.Repeat = prev.Repeat
			b.Delay = prev.Delay
			b.ExtraLines = prev.ExtraLines
		}
		b.ActionType, b.ActionValue = lircrc.DetectAction(b.Config)

		if existingIdx >= 0 {
			a.bindings[existingIdx] = b
			if oldIdx >= 0 && oldIdx != existingIdx {
				a.bindings = append(a.bindings[:oldIdx], a.bindings[oldIdx+1:]...)
			}
		} else if oldIdx >= 0 {
			a.bindings[oldIdx] = b
		} else {
			a.bindings = append(a.bindings, b)
		}
		if err := lircrc.WriteFile(a.cfg.LircrcPath, a.bindings); err != nil {
			dialog.ShowError(err, a.win)
			return
		}
		a.applyChanges(remoteChanged)
	}, a.win)
	d.Resize(fyne.NewSize(640, 480))
	d.Show()
}

func (a *App) upsertRemoteButton(remoteName, oldButtonName, buttonName, hexCode string) {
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

	if oldButtonName != "" && oldButtonName != buttonName {
		if oldIdx, oldBtn := target.FindButton(oldButtonName); oldBtn != nil {
			if _, dup := target.FindButton(buttonName); dup != nil {
				dup.Code = hexCode
				target.Codes = append(target.Codes[:oldIdx], target.Codes[oldIdx+1:]...)
			} else {
				oldBtn.Name = buttonName
				oldBtn.Code = hexCode
			}
			if _, err := lircd.SaveRemote(a.cfg.LircdDir, *target); err != nil {
				dialog.ShowError(err, a.win)
			}
			return
		}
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
