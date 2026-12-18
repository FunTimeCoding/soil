package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/docker/hub/tag"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustTags(x context.Context, image string) []*tag.Tag {
	result, e := c.Tags(x, image)
	errors.PanicOnError(e)

	return result
}
