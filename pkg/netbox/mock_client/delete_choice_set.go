package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/choice_set"
	"slices"
)

func (c *Client) DeleteChoiceSet(
	x context.Context,
	name string,
) error {
	if c.Failure != nil {
		return c.Failure
	}

	v, e := c.ChoiceSet(x, name)

	if e != nil {
		return e
	}

	c.sets = slices.DeleteFunc(
		c.sets,
		func(x *choice_set.Set) bool { return x == v },
	)
	c.record("DeleteChoiceSet", name)

	return nil
}
