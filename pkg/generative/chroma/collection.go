package chroma

import (
	"context"
	"github.com/amikos-tech/chroma-go/pkg/api/v2"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) Collection(
	x context.Context,
	name string,
	o ...v2.CreateCollectionOption,
) v2.Collection {
	result, e := c.client.GetOrCreateCollection(x, name, o...)
	errors.PanicOnError(e)

	return result
}
