package mock_client

import (
	"github.com/funtimecoding/soil/pkg/netbox/choice_set"
	"slices"
)

func (c *Client) RemoveChoiceSetChoice(
	name string,
	choice string,
) (*choice_set.Set, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	v, e := c.ChoiceSet(name)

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
