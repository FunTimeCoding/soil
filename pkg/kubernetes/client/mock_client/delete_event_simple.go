package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/event"
)

func (c *Client) DeleteEventSimple(_ context.Context, _ *event.Event) error {
	return c.Failure
}
