package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/netbox/choice_set"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
)

func (c *Client) ChoiceSet(
	_ context.Context,
	n string,
) (*choice_set.Set, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	for _, v := range c.sets {
		if v.Name == n {
			return v, nil
		}
	}

	return nil, not_found.New(constant.ChoiceSetKind, n)
}
