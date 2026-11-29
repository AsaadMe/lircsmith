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
	signal string
	action string
}

func (a *App) buildMonitorView() fyne.CanvasObject {
	heroTitle := canvas.NewText("Waiting for IR signal...", color.NRGBA{R: 248, G: 250, B: 252, A: 255})
	heroTitle.TextSize = 24
	heroTitle.TextStyle = fyne.TextStyle{Bold: true}

	heroSub := widget.NewLabel("Press any button on your remote — decoded and raw signals appear automatically.")
	heroAction := widget.NewLabel("")

	var lastRemote, lastButton string
	bindQuickBtn := widget.NewButtonWithIcon("Bind Action...", theme.ContentAddIcon(), func() {
		if lastButton != "" {
			a.openBindingFor(lastRemote, lastButton)
		}
	})
	bindQuickBtn.Hide()

	heroBox := container.NewPadded(container.NewBorder(
		nil, nil, nil, container.NewCenter(bindQuickBtn),
		container.NewVBox(heroTitle, heroSub, heroAction),
	))
	heroBg := canvas.NewRectangle(color.NRGBA{R: 27, G: 33, B: 46, A: 255})
	heroBg.CornerRadius = 8
	heroPanel := container.NewStack(heroBg, heroBox)

	var events []logEntry
	var eventsMu sync.Mutex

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
			sigLbl := widget.NewLabel("sharp · KEY_RIGHT")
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
			// Objects order in NewBorder: content (sigLbl), left (HBox), right (actLbl)
			sigLbl := border.Objects[0].(*widget.Label)
			left := border.Objects[1].(*fyne.Container)
			actLbl := border.Objects[2].(*widget.Label)

			left.Objects[0].(*widget.Label).SetText(e.time)
			left.Objects[1].(*widget.Label).SetText(e.kind)
			sigLbl.SetText(e.signal)
			actLbl.SetText(e.action)
		},
	)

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
					lastRemote = e.Remote
					lastButton = e.Button
					heroTitle.Text = e.Button
					heroTitle.Refresh()
					heroSub.SetText(fmt.Sprintf("Remote: %s  ·  Code: %s  ·  Repeat: %d", e.Remote, e.Code, e.Repeat))

					actText := "Unbound"
					if b := a.findBindingForButton(e.Remote, e.Button); b != nil {
						actText = b.Summary()
						heroAction.SetText("Action: " + actText)
						bindQuickBtn.Hide()
					} else {
						heroAction.SetText("No action bound to this button yet")
						bindQuickBtn.Show()
					}

					eventsMu.Lock()
					events = append([]logEntry{{
						time:   ts,
						kind:   "DECODED",
						signal: fmt.Sprintf("%s · %s (%s)", e.Remote, e.Button, e.Code),
						action: actText,
					}}, events...)
				default:
					lastRemote = ""
					lastButton = ""
					bindQuickBtn.Hide()
					heroTitle.Text = "Raw IR Signal"
					heroTitle.Refresh()
					heroSub.SetText(e.RawLine)
					heroAction.SetText("Unrecognized or raw hardware burst")

					eventsMu.Lock()
					events = append([]logEntry{{
						time:   ts,
						kind:   "RAW",
						signal: e.RawLine,
						action: "raw pulse",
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
		eventsMu.Unlock()
		eventList.Refresh()
	})
	clearBtn.Importance = widget.LowImportance

	controls := container.NewBorder(
		nil, nil,
		listenStatus,
		container.NewHBox(toggleBtn, clearBtn),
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
					})
				}),
				widget.NewButton("sharp · KEY_LEFT", func() {
					a.backend.SimulateEvent(backend.IREvent{
						Kind: backend.EventDecoded, Remote: "sharp", Button: "KEY_LEFT", Code: "0x43AE",
					})
				}),
				widget.NewButton("sharp · KEY_MENU (unbound)", func() {
					a.backend.SimulateEvent(backend.IREvent{
						Kind: backend.EventDecoded, Remote: "sharp", Button: "KEY_MENU", Code: "0x4099",
					})
				}),
				widget.NewButton("Raw Signal", func() {
					a.backend.SimulateEvent(backend.IREvent{
						Kind: backend.EventRaw, RawLine: "14 signals (pulse 253 · space 1862 · pulse 253 · space 807 ...)",
					})
				}),
			),
		)
	}

	// Automatically start listening when the app opens.
	startListening()

	top := container.NewVBox(controls, heroPanel)
	return container.NewBorder(top, footer, nil, nil, eventList)
}
