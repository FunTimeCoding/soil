package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/choice_set"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) ChoiceSets(x context.Context) ([]*choice_set.Set, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.CustomFieldChoiceSet, bool, error) {
			result, _, f := c.client.ExtrasAPI.ExtrasCustomFieldChoiceSetsList(
				x,
			).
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

	return choice_set.NewSlice(rows), nil
}
