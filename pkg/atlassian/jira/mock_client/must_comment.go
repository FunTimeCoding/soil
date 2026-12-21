package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustComment(
	x context.Context,
	key string,
	body string,
) {
	errors.Panic(c.Comment(x, key, body))
}
