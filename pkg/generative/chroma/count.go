package chroma

import (
	"context"
	"github.com/amikos-tech/chroma-go/pkg/api/v2"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) Count(x context.Context, l v2.Collection) int {
	result, e := l.Count(x)
	errors.PanicOnError(e)

	return result
}
