package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/event"
)

func (c *Client) MustEventsSimple(
	_ context.Context,
	_ bool,
	_ bool,
) []*event.Event {
	return nil
}
