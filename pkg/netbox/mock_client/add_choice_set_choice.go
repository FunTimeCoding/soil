package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/choice_set"
	"slices"
)

func (c *Client) AddChoiceSetChoice(
	x context.Context,
	name string,
	choice string,
) (*choice_set.Set, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	v, e := c.ChoiceSet(x, name)

	if e != nil {
		return nil, e
	}

	if !slices.Contains(v.Choices, choice) {
		v.Choices = append(v.Choices, choice)
	}

	c.record("AddChoiceSetChoice", name)

	return v, nil
}
