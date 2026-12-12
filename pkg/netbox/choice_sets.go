package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/choice_set"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) ChoiceSets(x context.Context) ([]*choice_set.Set, error) {
	result, _, e := c.client.ExtrasAPI.ExtrasCustomFieldChoiceSetsList(
		x,
	).Limit(constant.PageLimit).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return choice_set.NewSlice(result.Results), nil
}
