package chroma

import (
	"context"
	"github.com/amikos-tech/chroma-go/pkg/api/v2"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) Collections(x context.Context) []v2.Collection {
	result, e := c.client.ListCollections(x)
	errors.PanicOnError(e)

	return result
}
