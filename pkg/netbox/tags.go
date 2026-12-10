package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/tag"
)

func (c *Client) Tags(x context.Context) ([]*tag.Tag, error) {
	if len(c.cache.Tags) != 0 {
		return c.cache.Tags, nil
	}

	result, _, e := c.client.ExtrasAPI.ExtrasTagsList(x).Limit(
		constant.PageLimit,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	c.cache.Tags = tag.NewSlice(result.Results)

	return c.cache.Tags, nil
}
