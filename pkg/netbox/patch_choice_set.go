package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/choice_set"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) patchChoiceSet(
	x context.Context,
	v *choice_set.Set,
	choices []string,
) (*choice_set.Set, error) {
	q := netbox.NewPatchedWritableCustomFieldChoiceSetRequest()
	q.SetExtraChoices(extraChoices(choices))
	result, _, e := c.client.ExtrasAPI.ExtrasCustomFieldChoiceSetsPartialUpdate(
		x,
		v.Identifier,
	).PatchedWritableCustomFieldChoiceSetRequest(*q).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return choice_set.New(result), nil
}
