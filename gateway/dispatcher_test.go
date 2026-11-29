package gateway

import (
	"context"
	"encoding/json"
	"testing"
)

func TestGroupedHandlersShareDecode(t *testing.T) {
	d := NewDispatcher()
	var calls int
	for i := 0; i < 3; i++ {
		On(d, func(ctx context.Context, e *MessageCreate) error {
			if e.Content != "hola" {
				t.Errorf("content %q", e.Content)
			}
			calls++
			return nil
		})
	}
	raw := json.RawMessage(`{"id":"1","channel_id":"2","author":{"id":"3","username":"u"},"content":"hola","timestamp":"2024-01-01T00:00:00Z","pinned":false,"type":0}`)
	d.dispatch(context.Background(), "MESSAGE_CREATE", raw)
	if calls != 3 {
		t.Fatalf("handlers called %d, want 3", calls)
	}
	if n := len(d.handlers["MESSAGE_CREATE"]); n != 1 {
		t.Fatalf("groups %d, want 1 shared decode", n)
	}
}

func TestPointerTRegistration(t *testing.T) {
	d := NewDispatcher()
	done := make(chan string, 1)
	On[*MessageCreate](d, func(ctx context.Context, e **MessageCreate) error {
		done <- (*e).Content
		return nil
	})
	raw := json.RawMessage(`{"id":"1","channel_id":"2","author":{"id":"3","username":"u"},"content":"hola","timestamp":"2024-01-01T00:00:00Z","pinned":false,"type":0}`)
	d.dispatch(context.Background(), "MESSAGE_CREATE", raw)
	select {
	case got := <-done:
		if got != "hola" {
			t.Fatalf("got %q", got)
		}
	default:
		t.Fatal("pointer-T handler no llamado")
	}
}

func TestHandlerPanicRecovered(t *testing.T) {
	d := NewDispatcher()
	errs := make(chan string, 2)
	d.OnError(func(event string, err error) { errs <- event })
	OnFunc[MessageCreate](d, "MESSAGE_CREATE", func(ctx context.Context, e *MessageCreate) error {
		panic("boom")
	})
	second := false
	On(d, func(ctx context.Context, e *MessageCreate) error { second = true; return nil })
	raw := json.RawMessage(`{"id":"1","channel_id":"2"}`)
	d.dispatch(context.Background(), "MESSAGE_CREATE", raw)
	if !second {
		t.Fatal("sibling handler skipped after panic")
	}
	select {
	case ev := <-errs:
		if ev != "MESSAGE_CREATE" {
			t.Fatalf("event %q", ev)
		}
	default:
		t.Fatal("onError no llamado tras panic")
	}
}

func TestTypedDispatch(t *testing.T) {
	d := NewDispatcher()
	done := make(chan string, 1)
	On(d, func(ctx context.Context, e *MessageCreate) error {
		done <- e.Content
		return nil
	})
	raw := json.RawMessage(`{"id":"1","channel_id":"2","author":{"id":"3","username":"u"},"content":"hola","timestamp":"2024-01-01T00:00:00Z","pinned":false,"type":0}`)
	d.dispatch(context.Background(), "MESSAGE_CREATE", raw)
	select {
	case got := <-done:
		if got != "hola" {
			t.Fatalf("got %q", got)
		}
	default:
		t.Fatal("handler no llamado")
	}
}
