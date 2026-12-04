package ui

import (
	"context"
	"fmt"
	"sync"

	"fyne.io/fyne/v2"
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
	var events []logEntry
	var eventsMu sync.Mutex
	selectedRow := -1

	var addSelectedBtn *widget.Button
	setAddBtnActive := func(active bool) {
		if addSelectedBtn == nil {
			return
		}
		if active {
			addSelectedBtn.Importance = widget.HighImportance
			addSelectedBtn.Enable()
		} else {
			addSelectedBtn.Importance = widget.MediumImportance
			addSelectedBtn.Disable()
		}
		addSelectedBtn.Refresh()
	}

	addSelectedBtn = widget.NewButtonWithIcon("Add / Bind Selected", theme.ContentAddIcon(), func() {
		eventsMu.Lock()
		if selectedRow < 0 || selectedRow >= len(events) {
			eventsMu.Unlock()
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
	setAddBtnActive(false)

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
		eventsMu.Lock()
		selectedRow = id
		valid := id >= 0 && id < len(events)
		eventsMu.Unlock()
		setAddBtnActive(valid)
	}
	eventList.OnUnselected = func(widget.ListItemID) {
		eventsMu.Lock()
		selectedRow = -1
		eventsMu.Unlock()
		setAddBtnActive(false)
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
					actText := "Unbound"
					if b := a.findBindingForButton(e.Remote, e.Button); b != nil {
						actText = b.Summary()
					}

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
				if selectedRow >= 0 {
					selectedRow++
					if selectedRow >= len(events) {
						selectedRow = -1
						eventsMu.Unlock()
						eventList.UnselectAll()
						setAddBtnActive(false)
						eventList.Refresh()
						continue
					}
					row := selectedRow
					eventsMu.Unlock()
					eventList.Select(row)
					eventList.Refresh()
					continue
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
		setAddBtnActive(false)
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
	a.pauseMonitor = func() bool {
		if cancelListen == nil {
			return false
		}
		stopListening()
		return true
	}
	a.resumeMonitor = func() {
		if cancelListen == nil {
			startListening()
		}
	}

	top := container.NewVBox(controls, widget.NewSeparator())
	return container.NewBorder(top, footer, nil, nil, eventList)
}
