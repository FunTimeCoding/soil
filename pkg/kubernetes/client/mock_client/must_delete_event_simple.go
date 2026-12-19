package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/event"
)

func (c *Client) MustDeleteEventSimple(_ context.Context, _ *event.Event) {}
