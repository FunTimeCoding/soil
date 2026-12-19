package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/custom_field"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) CustomFields(x context.Context) ([]*custom_field.Field, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.CustomField, bool, error) {
			result, _, f := c.client.ExtrasAPI.ExtrasCustomFieldsList(x).
				Limit(limit).
				Offset(offset).
				Execute()

			if f != nil {
				return nil, false, refusal.Classify(f)
			}

			return result.Results, result.Next.Get() != nil, nil
		},
	)

	if e != nil {
		return nil, e
	}

	return custom_field.NewSlice(rows), nil
}
