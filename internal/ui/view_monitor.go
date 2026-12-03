package ui

import (
	"context"
	"fmt"
	"image/color"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"lircsmith/internal/backend"
)

type logEntry struct {
	time   string
	kind   string
	remote string
	button string
	code   string
	signal string
	action string
}

func (a *App) buildMonitorView() fyne.CanvasObject {
	heroTitle := canvas.NewText("Waiting for IR signal...", color.NRGBA{R: 248, G: 250, B: 252, A: 255})
	heroTitle.TextSize = 28
	heroTitle.TextStyle = fyne.TextStyle{Bold: true}

	heroSub := widget.NewLabel("Press any button on your remote — decoded and raw signals appear automatically.")
	heroAction := widget.NewLabel("")

	var lastRemote, lastButton, lastCode string
	var lastIsRaw bool
	heroAssignBtn := widget.NewButtonWithIcon("Add / Bind...", theme.ContentAddIcon(), func() {
		if lastIsRaw {
			a.showRawActionChooser()
			return
		}
		a.showAssignDialog(lastRemote, lastButton, lastCode)
	})
	heroAssignBtn.Importance = widget.HighImportance
	heroAssignBtn.Hide()

	heroBox := container.NewPadded(container.NewBorder(
		nil, nil, nil, container.NewCenter(heroAssignBtn),
		container.NewVBox(heroTitle, heroSub, heroAction),
	))
	heroBg := canvas.NewRectangle(color.NRGBA{R: 27, G: 33, B: 46, A: 255})
	heroBg.CornerRadius = 8
	heroPanel := container.NewStack(heroBg, heroBox)

	var events []logEntry
	var eventsMu sync.Mutex
	selectedRow := -1

	addSelectedBtn := widget.NewButtonWithIcon("Add / Bind Selected", theme.ContentAddIcon(), func() {
		eventsMu.Lock()
		if selectedRow < 0 || selectedRow >= len(events) {
			eventsMu.Unlock()
			if lastIsRaw {
				a.showRawActionChooser()
				return
			}
			a.showAssignDialog(lastRemote, lastButton, lastCode)
			return
		}
		e := events[selectedRow]
		eventsMu.Unlock()
		if e.kind == "RAW" {
			a.showRawActionChooser()
			return
		}
		a.showAssignDialog(e.remote, e.button, e.code)
	})

	eventList := widget.NewList(
		func() int {
			eventsMu.Lock()
			defer eventsMu.Unlock()
			return len(events)
		},
		func() fyne.CanvasObject {
			timeLbl := widget.NewLabel("15:04:05")
			kindLbl := widget.NewLabel("DECODED")
			kindLbl.TextStyle = fyne.TextStyle{Bold: true}
			sigLbl := widget.NewLabel("sharp · KEY_RIGHT (0x406e)")
			actLbl := widget.NewLabel("MPV: Seek Forward +10s")
			left := container.NewHBox(timeLbl, kindLbl)
			return container.NewBorder(nil, nil, left, actLbl, sigLbl)
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			eventsMu.Lock()
			if id < 0 || id >= len(events) {
				eventsMu.Unlock()
				return
			}
			e := events[id]
			eventsMu.Unlock()

			border := obj.(*fyne.Container)
			sigLbl := border.Objects[0].(*widget.Label)
			left := border.Objects[1].(*fyne.Container)
			actLbl := border.Objects[2].(*widget.Label)

			left.Objects[0].(*widget.Label).SetText(e.time)
			left.Objects[1].(*widget.Label).SetText(e.kind)
			sigLbl.SetText(e.signal)
			actLbl.SetText(e.action)
		},
	)
	eventList.OnSelected = func(id widget.ListItemID) {
		selectedRow = id
	}

	listenStatus := widget.NewLabel("● Listening (decoded + raw)")
	var cancelListen context.CancelFunc
	var toggleBtn *widget.Button

	stopListening := func() {
		if cancelListen != nil {
			cancelListen()
			cancelListen = nil
		}
		if toggleBtn != nil {
			toggleBtn.SetText("Resume")
			toggleBtn.SetIcon(theme.MediaPlayIcon())
		}
		listenStatus.SetText("○ Paused")
	}

	startListening := func() {
		if cancelListen != nil {
			cancelListen()
			cancelListen = nil
		}
		ctx, cancel := context.WithCancel(context.Background())
		cancelListen = cancel

		ch, err := a.backend.StreamAll(ctx)
		if err != nil {
			cancel()
			cancelListen = nil
			dialog.ShowError(err, a.win)
			return
		}

		if toggleBtn != nil {
			toggleBtn.SetText("Pause")
			toggleBtn.SetIcon(theme.MediaPauseIcon())
		}
		listenStatus.SetText("● Listening (decoded + raw)")

		go func() {
			for ev := range ch {
				e := ev
				ts := e.Timestamp.Format("15:04:05")

				switch e.Kind {
				case backend.EventStatus:
					listenStatus.SetText("● Listening  ·  " + e.RawLine)
					continue
				case backend.EventDecoded:
					lastIsRaw = false
					lastRemote = e.Remote
					lastButton = e.Button
					lastCode = e.Code
					heroTitle.Text = fmt.Sprintf("%s · %s", e.Remote, e.Button)
					heroTitle.Refresh()

					sub := fmt.Sprintf("Code: %s   ·   Repeat: %d", e.Code, e.Repeat)
					if e.RawLine != "" {
						sub += "   ·   " + e.RawLine
					}
					heroSub.SetText(sub)

					actText := "Unbound"
					if b := a.findBindingForButton(e.Remote, e.Button); b != nil {
						actText = b.Summary()
						heroAction.SetText("Action: " + actText)
					} else {
						heroAction.SetText("No action bound yet")
					}
					heroAssignBtn.SetText("Add / Bind...")
					heroAssignBtn.Show()

					sig := fmt.Sprintf("%s · %s (%s)", e.Remote, e.Button, e.Code)
					if e.RawLine != "" {
						sig += "  ·  " + e.RawLine
					}

					eventsMu.Lock()
					events = append([]logEntry{{
						time:   ts,
						kind:   "DECODED",
						remote: e.Remote,
						button: e.Button,
						code:   e.Code,
						signal: sig,
						action: actText,
					}}, events...)
				default:
					lastIsRaw = true
					lastRemote = ""
					lastButton = ""
					lastCode = ""
					heroTitle.Text = "Raw IR Signal"
					heroTitle.Refresh()
					heroSub.SetText(e.RawLine)
					heroAction.SetText("Unrecognized button — add to an existing remote or record a new remote")
					heroAssignBtn.SetText("Record Key / Remote...")
					heroAssignBtn.Show()

					eventsMu.Lock()
					events = append([]logEntry{{
						time:   ts,
						kind:   "RAW",
						signal: e.RawLine,
						action: "unrecognized",
					}}, events...)
				}

				if len(events) > 100 {
					events = events[:100]
				}
				eventsMu.Unlock()
				eventList.Refresh()
			}
		}()
	}

	toggleBtn = widget.NewButtonWithIcon("Pause", theme.MediaPauseIcon(), func() {
		if cancelListen != nil {
			stopListening()
		} else {
			startListening()
		}
	})
	toggleBtn.Importance = widget.LowImportance

	clearBtn := widget.NewButtonWithIcon("Clear", theme.DeleteIcon(), func() {
		eventsMu.Lock()
		events = nil
		selectedRow = -1
		eventsMu.Unlock()
		eventList.UnselectAll()
		eventList.Refresh()
	})
	clearBtn.Importance = widget.LowImportance

	controls := container.NewBorder(
		nil, nil,
		listenStatus,
		container.NewHBox(addSelectedBtn, toggleBtn, clearBtn),
	)

	var footer fyne.CanvasObject
	if a.backend.IsMock() {
		footer = container.NewVBox(
			widget.NewSeparator(),
			container.NewHBox(
				widget.NewLabel("Simulate:"),
				widget.NewButton("sharp · KEY_RIGHT", func() {
					a.backend.SimulateEvent(backend.IREvent{
						Kind: backend.EventDecoded, Remote: "sharp", Button: "KEY_RIGHT", Code: "0x406E",
						RawLine: "95 pulses (pulse 220 · space 1877 ...)",
					})
				}),
				widget.NewButton("sharp · KEY_LEFT", func() {
					a.backend.SimulateEvent(backend.IREvent{
						Kind: backend.EventDecoded, Remote: "sharp", Button: "KEY_LEFT", Code: "0x43AE",
						RawLine: "95 pulses (pulse 220 · space 1877 ...)",
					})
				}),
				widget.NewButton("sharp · KEY_MENU (unbound)", func() {
					a.backend.SimulateEvent(backend.IREvent{
						Kind: backend.EventDecoded, Remote: "sharp", Button: "KEY_MENU", Code: "0x4099",
						RawLine: "95 pulses (pulse 220 · space 829 ...)",
					})
				}),
				widget.NewButton("Raw Signal", func() {
					a.backend.SimulateEvent(backend.IREvent{
						Kind: backend.EventRaw, RawLine: "48 pulses (pulse 253 · space 1862 ...)",
					})
				}),
			),
		)
	}

	startListening()

	top := container.NewVBox(controls, heroPanel)
	return container.NewBorder(top, footer, nil, nil, eventList)
}
