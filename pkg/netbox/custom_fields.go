package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/custom_field"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) CustomFields(x context.Context) ([]*custom_field.Field, error) {
	result, _, e := c.client.ExtrasAPI.ExtrasCustomFieldsList(x).Limit(
		constant.PageLimit,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return custom_field.NewSlice(result.Results), nil
}
