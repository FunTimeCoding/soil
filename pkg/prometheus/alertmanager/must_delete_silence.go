package alertmanager

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustDeleteSilence(x context.Context, identifier string) {
	errors.Panic(c.DeleteSilence(x, identifier))
}
