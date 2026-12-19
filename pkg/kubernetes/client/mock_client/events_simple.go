package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/event"
)

func (c *Client) EventsSimple(
	_ context.Context,
	_ bool,
	_ bool,
) ([]*event.Event, error) {
	return nil, c.Failure
}
