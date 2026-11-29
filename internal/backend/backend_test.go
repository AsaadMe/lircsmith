package backend

import (
	"context"
	"testing"
	"time"
)

func TestMockStreamAllReceivesBothKinds(t *testing.T) {
	m := NewMock()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ch, err := m.StreamAll(ctx)
	if err != nil {
		t.Fatalf("StreamAll failed: %v", err)
	}

	m.SimulateEvent(IREvent{Kind: EventDecoded, Remote: "sharp", Button: "KEY_RIGHT", Code: "0x406E"})
	m.SimulateEvent(IREvent{Kind: EventRaw, RawLine: "pulse 253 · space 1862"})

	for i, want := range []EventKind{EventDecoded, EventRaw} {
		select {
		case ev := <-ch:
			if ev.Kind != want {
				t.Fatalf("event %d: got kind %q, want %q", i, ev.Kind, want)
			}
		case <-time.After(time.Second):
			t.Fatalf("timed out waiting for event %d", i)
		}
	}
}

func TestParseIrwLine(t *testing.T) {
	ev := parseIrwLine("000000000000406e 00 KEY_RIGHT sharp")
	if ev.Kind != EventDecoded || ev.Remote != "sharp" || ev.Button != "KEY_RIGHT" || ev.Code != "0x0000406e" {
		t.Fatalf("unexpected parsed irw event: %+v", ev)
	}
}
