package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/custom_field"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) createField(
	x context.Context,
	q *netbox.WritableCustomFieldRequest,
) (*custom_field.Field, error) {
	result, _, e := c.client.ExtrasAPI.ExtrasCustomFieldsCreate(
		x,
	).WritableCustomFieldRequest(*q).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return custom_field.New(result), nil
}
