package backend

import (
	"context"
	"time"
)

// EventKind distinguishes decoded LIRC button events from raw mode2 signals.
type EventKind string

const (
	EventDecoded EventKind = "decoded"
	EventRaw     EventKind = "raw"
	EventStatus  EventKind = "status"
)

// IREvent represents a single IR signal, decoded button press, or stream status note.
type IREvent struct {
	Timestamp time.Time
	Kind      EventKind
	Remote    string
	Button    string
	Code      string
	Repeat    int
	RawLine   string
}

// ServiceStatus summarizes the local LIRC environment.
type ServiceStatus struct {
	IsMock          bool
	LircdActive     bool
	IrexecActive    bool
	DeviceExists    bool
	MpvSocketExists bool
}

// Backend abstracts real Linux LIRC tools vs. mock simulation.
type Backend interface {
	IsMock() bool
	StreamAll(ctx context.Context) (<-chan IREvent, error)
	StreamRawBursts(ctx context.Context) (<-chan []string, error)
	RunIrrecord(ctx context.Context, outputPath string) (<-chan string, func(input string) error, error)
	RunIrrecordUpdate(ctx context.Context, existingPath string) (<-chan string, func(input string) error, error)
	GetStatus() ServiceStatus
	RestartService(name string) error
	RunCommand(cmd string) (string, error)
	SimulateEvent(ev IREvent) // No-op on RealBackend; emits event on MockBackend
	SimulateRawBurst(lines []string)
}
