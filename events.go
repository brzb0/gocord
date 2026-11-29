package gocord

import (
	"context"

	"github.com/brzb0/gocord/gateway"
)

// On registers a typed gateway handler on the client.
// Example: gocord.On[gateway.MessageCreate](c, handler)
func On[T any](c *Client, fn func(ctx context.Context, e *T) error) {
	gateway.On[T](c.disp, fn)
}

// OnError sets the gateway dispatch error handler.
func (c *Client) OnError(fn func(event string, err error)) {
	c.disp.OnError(fn)
}
