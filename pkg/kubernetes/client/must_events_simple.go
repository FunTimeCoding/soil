package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/event"
)

func (c *Client) MustEventsSimple(
	x context.Context,
	normal bool,
	warning bool,
) []*event.Event {
	result, e := c.EventsSimple(x, normal, warning)
	errors.PanicOnError(e)

	return result
}
