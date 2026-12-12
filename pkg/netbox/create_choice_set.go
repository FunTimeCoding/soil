package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/choice_set"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) CreateChoiceSet(
	x context.Context,
	name string,
	choices []string,
) (*choice_set.Set, error) {
	q := netbox.NewWritableCustomFieldChoiceSetRequest(
		extraChoices(choices),
		name,
	)
	result, _, e := c.client.ExtrasAPI.ExtrasCustomFieldChoiceSetsCreate(
		x,
	).WritableCustomFieldChoiceSetRequest(*q).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return choice_set.New(result), nil
}
