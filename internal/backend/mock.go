package backend

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// MockBackend simulates LIRC hardware and systemd services for VM development.
type MockBackend struct {
	mu           sync.Mutex
	lircdActive  bool
	irexecActive bool
	listeners    map[int]chan IREvent
	burstSubs    map[int]chan []string
	nextID       int
}

func NewMock() *MockBackend {
	return &MockBackend{
		lircdActive:  true,
		irexecActive: true,
		listeners:    make(map[int]chan IREvent),
		burstSubs:    make(map[int]chan []string),
	}
}

func (m *MockBackend) IsMock() bool { return true }

func (m *MockBackend) SimulateEvent(ev IREvent) {
	if ev.Timestamp.IsZero() {
		ev.Timestamp = time.Now()
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, ch := range m.listeners {
		select {
		case ch <- ev:
		default:
		}
	}
}

func (m *MockBackend) SimulateRawBurst(lines []string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, ch := range m.burstSubs {
		select {
		case ch <- lines:
		default:
		}
	}
}

func (m *MockBackend) StreamRawBursts(ctx context.Context) (<-chan []string, error) {
	ch := make(chan []string, 16)
	m.mu.Lock()
	id := m.nextID
	m.nextID++
	m.burstSubs[id] = ch
	m.mu.Unlock()

	out := make(chan []string, 16)
	go func() {
		defer close(out)
		defer func() {
			m.mu.Lock()
			delete(m.burstSubs, id)
			m.mu.Unlock()
		}()
		for {
			select {
			case <-ctx.Done():
				return
			case b := <-ch:
				out <- b
			}
		}
	}()
	return out, nil
}

// StreamAll streams both simulated decoded and raw IR events on a single channel.
func (m *MockBackend) StreamAll(ctx context.Context) (<-chan IREvent, error) {
	ch := make(chan IREvent, 32)
	m.mu.Lock()
	id := m.nextID
	m.nextID++
	m.listeners[id] = ch
	m.mu.Unlock()

	out := make(chan IREvent, 32)
	go func() {
		defer close(out)
		defer func() {
			m.mu.Lock()
			delete(m.listeners, id)
			m.mu.Unlock()
		}()
		for {
			select {
			case <-ctx.Done():
				return
			case ev := <-ch:
				out <- ev
			}
		}
	}()
	return out, nil
}

// StreamAll streams both simulated decoded and raw IR events on a single channel.

func (m *MockBackend) RunIrrecord(ctx context.Context, outputPath string) (<-chan string, func(string) error, error) {
	return m.mockIrrecord(ctx, outputPath, false)
}

func (m *MockBackend) RunIrrecordUpdate(ctx context.Context, existingPath string) (<-chan string, func(string) error, error) {
	return m.mockIrrecord(ctx, existingPath, true)
}

func (m *MockBackend) mockIrrecord(ctx context.Context, path string, update bool) (<-chan string, func(string) error, error) {
	out := make(chan string, 16)
	go func() {
		defer close(out)
		if update {
			out <- "[MOCK irrecord -u] Updating: " + path
			out <- "[MOCK irrecord -u] Enter name of new button (e.g. KEY_MUTE), then press it on remote..."
		} else {
			out <- "[MOCK irrecord] Output target: " + path
			out <- "[MOCK irrecord] Press RETURN to start recording..."
		}
		<-ctx.Done()
	}()
	send := func(input string) error {
		select {
		case out <- fmt.Sprintf("[MOCK input] %q received", input):
		default:
		}
		return nil
	}
	return out, send, nil
}

func (m *MockBackend) GetStatus() ServiceStatus {
	m.mu.Lock()
	defer m.mu.Unlock()
	return ServiceStatus{
		IsMock:          true,
		LircdActive:     m.lircdActive,
		IrexecActive:    m.irexecActive,
		DeviceExists:    true,
		MpvSocketExists: true,
	}
}

func (m *MockBackend) RestartService(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if name == "lircd" {
		m.lircdActive = true
	} else if name == "irexec" {
		m.irexecActive = true
	}
	return nil
}

func (m *MockBackend) RunCommand(cmd string) (string, error) {
	return fmt.Sprintf("[MOCK] Executed: %s", cmd), nil
}
