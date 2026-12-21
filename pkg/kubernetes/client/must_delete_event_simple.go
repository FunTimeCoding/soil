package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/event"
)

func (c *Client) MustDeleteEventSimple(x context.Context, v *event.Event) {
	errors.Panic(c.DeleteEventSimple(x, v))
}
