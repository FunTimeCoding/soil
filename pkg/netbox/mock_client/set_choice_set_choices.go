package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/choice_set"
)

func (c *Client) SetChoiceSetChoices(
	x context.Context,
	name string,
	choices []string,
) (*choice_set.Set, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	v, e := c.ChoiceSet(x, name)

	if e != nil {
		return nil, e
	}

	v.Choices = choices
	c.record("SetChoiceSetChoices", name)

	return v, nil
}
