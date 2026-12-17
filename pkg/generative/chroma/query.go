package chroma

import (
	"context"
	"github.com/amikos-tech/chroma-go/pkg/api/v2"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) Query(
	x context.Context,
	l v2.Collection,
	o ...v2.CollectionQueryOption,
) v2.QueryResult {
	result, e := l.Query(x, o...)
	errors.PanicOnError(e)

	return result
}
