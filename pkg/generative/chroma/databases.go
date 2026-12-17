package chroma

import (
	"context"
	"github.com/amikos-tech/chroma-go/pkg/api/v2"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) Databases(x context.Context, t v2.Tenant) []v2.Database {
	result, e := c.client.ListDatabases(x, t)
	errors.PanicOnError(e)

	return result
}
