package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/choice_set"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/name_match"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) ChoiceSet(
	x context.Context,
	n string,
) (*choice_set.Set, error) {
	listed, _, e := c.client.ExtrasAPI.ExtrasCustomFieldChoiceSetsList(x).
		Name([]string{n}).
		Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return name_match.Exact(
		choice_set.NewSlice(listed.Results),
		n,
		func(v *choice_set.Set) string { return v.Name },
		constant.ChoiceSetKind,
	)
}
