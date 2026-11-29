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

	m.SimulateEvent(IREvent{Kind: EventDecoded, Remote: "sharp", Button: "KEY_RIGHT", Code: "0x406E", RawLine: "95 pulses (pulse 220 ...)"})
	m.SimulateEvent(IREvent{Kind: EventRaw, RawLine: "48 pulses (pulse 253 ...)"})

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

func TestCorrelateEventsMergesRawAndDecoded(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	rawCh := make(chan IREvent, 2)
	decCh := make(chan IREvent, 2)
	done := make(chan struct{})
	out := make(chan IREvent, 4)

	go correlateEvents(ctx, rawCh, decCh, done, out)

	rawCh <- IREvent{Kind: EventRaw, RawLine: "95 pulses (pulse 220 ...)"}
	time.Sleep(20 * time.Millisecond)
	decCh <- IREvent{Kind: EventDecoded, Remote: "sharp", Button: "KEY_RIGHT", Code: "0x406e"}

	select {
	case ev := <-out:
		if ev.Kind != EventDecoded || ev.Button != "KEY_RIGHT" || ev.RawLine != "95 pulses (pulse 220 ...)" {
			t.Fatalf("expected merged decoded+raw event, got %+v", ev)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for correlated event")
	}

	// Ensure no extra raw event was emitted after merge
	select {
	case extra := <-out:
		t.Fatalf("unexpected extra event: %+v", extra)
	case <-time.After(300 * time.Millisecond):
	}
}

func TestParseIrwLine(t *testing.T) {
	ev := parseIrwLine("000000000000406e 00 KEY_RIGHT sharp")
	if ev.Kind != EventDecoded || ev.Remote != "sharp" || ev.Button != "KEY_RIGHT" || ev.Code != "0x0000406e" {
		t.Fatalf("unexpected parsed irw event: %+v", ev)
	}
}
