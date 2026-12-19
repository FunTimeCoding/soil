package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/choice_set"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/name_match"
)

func (c *Client) ChoiceSet(
	_ context.Context,
	n string,
) (*choice_set.Set, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return name_match.Exact(
		c.sets,
		n,
		func(v *choice_set.Set) string { return v.Name },
		constant.ChoiceSetKind,
	)
}
