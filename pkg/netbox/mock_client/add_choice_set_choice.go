package mock_client

import (
	"github.com/funtimecoding/soil/pkg/netbox/choice_set"
	"slices"
)

func (c *Client) AddChoiceSetChoice(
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

	if !slices.Contains(v.Choices, choice) {
		v.Choices = append(v.Choices, choice)
	}

	c.record("AddChoiceSetChoice", name)

	return v, nil
}
