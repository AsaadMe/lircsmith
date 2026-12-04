package ui

import (
	"image/color"
	"regexp"
	"strings"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

var ansiEscapeRe = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]|\x1b\][^\x07]*\x07`)

// irrecordTerminal is a focusable, monospace terminal widget that streams
// PTY output byte-by-byte and forwards keystrokes directly to the process.
type irrecordTerminal struct {
	widget.BaseWidget

	mu      sync.Mutex
	text    string
	onInput func(string)

	label  *widget.Label
	scroll *container.Scroll
	border *canvas.Rectangle
	bg     *canvas.Rectangle
}

func newIrrecordTerminal(onInput func(string)) *irrecordTerminal {
	t := &irrecordTerminal{
		onInput: onInput,
		label:   widget.NewLabel(""),
		border:  canvas.NewRectangle(color.NRGBA{R: 56, G: 189, B: 248, A: 255}),
		bg:      canvas.NewRectangle(color.NRGBA{R: 11, G: 15, B: 23, A: 255}),
	}
	t.label.TextStyle = fyne.TextStyle{Monospace: true}
	t.label.Wrapping = fyne.TextWrapWord
	t.scroll = container.NewVScroll(t.label)
	t.border.StrokeColor = color.NRGBA{R: 42, G: 50, B: 66, A: 255}
	t.border.StrokeWidth = 2
	t.border.FillColor = color.Transparent
	t.border.CornerRadius = 6
	t.bg.CornerRadius = 6
	t.ExtendBaseWidget(t)
	return t
}

func (t *irrecordTerminal) CreateRenderer() fyne.WidgetRenderer {
	content := container.NewStack(t.bg, container.NewPadded(t.scroll), t.border)
	return widget.NewSimpleRenderer(content)
}

func (t *irrecordTerminal) Tapped(*fyne.PointEvent) {
	if c := fyne.CurrentApp().Driver().CanvasForObject(t); c != nil {
		c.Focus(t)
	}
}

func (t *irrecordTerminal) FocusGained() {
	t.border.StrokeColor = color.NRGBA{R: 56, G: 189, B: 248, A: 255}
	t.border.Refresh()
}

func (t *irrecordTerminal) FocusLost() {
	t.border.StrokeColor = color.NRGBA{R: 42, G: 50, B: 66, A: 255}
	t.border.Refresh()
}

func (t *irrecordTerminal) TypedRune(r rune) {
	if t.onInput != nil {
		t.onInput(string(r))
	}
}

func (t *irrecordTerminal) TypedKey(ev *fyne.KeyEvent) {
	if t.onInput == nil {
		return
	}
	switch ev.Name {
	case fyne.KeyReturn, fyne.KeyEnter:
		t.onInput("\n")
	case fyne.KeyBackspace:
		t.onInput("\x7f")
	case fyne.KeyTab:
		t.onInput("\t")
	case fyne.KeyEscape:
		t.onInput("\x1b")
	}
}

func (t *irrecordTerminal) TypedShortcut(s fyne.Shortcut) {
	if t.onInput == nil {
		return
	}
	if _, ok := s.(*fyne.ShortcutCopy); ok {
		t.onInput("\x03")
	}
}

func (t *irrecordTerminal) SetText(s string) {
	t.mu.Lock()
	t.text = s
	t.mu.Unlock()
	t.label.SetText(s)
	t.scroll.ScrollToBottom()
}

// AppendOutput processes a raw PTY chunk (including dots without newlines,
// backspaces, carriage returns, and ANSI escapes) and updates the display immediately.
func (t *irrecordTerminal) AppendOutput(chunk string) {
	cleaned := ansiEscapeRe.ReplaceAllString(chunk, "")
	cleaned = strings.ReplaceAll(cleaned, "\r\n", "\n")

	t.mu.Lock()
	var buf strings.Builder
	buf.WriteString(t.text)
	cur := buf.String()

	for _, r := range cleaned {
		switch r {
		case '\r':
			// Overwrite current line on standalone CR
			if idx := strings.LastIndexByte(cur, '\n'); idx >= 0 {
				cur = cur[:idx+1]
			} else {
				cur = ""
			}
		case '\b', '\x7f':
			if len(cur) > 0 && cur[len(cur)-1] != '\n' {
				// Remove last UTF-8 rune on current line
				runes := []rune(cur)
				cur = string(runes[:len(runes)-1])
			}
		default:
			cur += string(r)
		}
	}
	// Keep terminal buffer bounded so long sessions stay snappy.
	if len(cur) > 32000 {
		cur = cur[len(cur)-32000:]
	}
	t.text = cur
	t.mu.Unlock()

	t.label.SetText(cur)
	t.scroll.ScrollToBottom()
}
