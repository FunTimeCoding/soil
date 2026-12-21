package confluence

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustDelete(
	x context.Context,
	pageIdentifier string,
) {
	errors.Panic(c.Delete(x, pageIdentifier))
}
