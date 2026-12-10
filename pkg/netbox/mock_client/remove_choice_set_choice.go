package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/choice_set"
	"slices"
)

func (c *Client) RemoveChoiceSetChoice(
	x context.Context,
	name string,
	choice string,
) (*choice_set.Set, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	v, e := c.ChoiceSet(x, name)

	if e != nil {
		return nil, e
	}

	v.Choices = slices.DeleteFunc(
		v.Choices,
		func(s string) bool { return s == choice },
	)
	c.record("RemoveChoiceSetChoice", name)

	return v, nil
}
