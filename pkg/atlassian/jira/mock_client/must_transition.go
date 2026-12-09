package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustTransition(
	x context.Context,
	key string,
	transitionIdentifier string,
) {
	errors.PanicOnError(c.Transition(x, key, transitionIdentifier))
}
