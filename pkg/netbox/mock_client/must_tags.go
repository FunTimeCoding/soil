package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/tag"
)

func (c *Client) MustTags(x context.Context) []*tag.Tag {
	result, e := c.Tags(x)
	errors.PanicOnError(e)

	return result
}
