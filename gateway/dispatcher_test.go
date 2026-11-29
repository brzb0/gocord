package gateway

import (
	"context"
	"encoding/json"
	"testing"
)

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
