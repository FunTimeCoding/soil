package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/tag"
	"github.com/netbox-community/go-netbox/v4"
)

func (c *Client) CreateTag(
	x context.Context,
	name string,
) (*tag.Tag, error) {
	q := netbox.NewTagRequest(name, slug(name))
	result, _, e := c.client.ExtrasAPI.ExtrasTagsCreate(x).TagRequest(
		*q,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	c.cache.Tags = nil

	return tag.New(result), nil
}
