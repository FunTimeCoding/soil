package netbox

import (
	"github.com/funtimecoding/soil/pkg/netbox/choice_set"
	"slices"
)

func (c *Client) AddChoiceSetChoice(
	name string,
	choice string,
) (*choice_set.Set, error) {
	v, e := c.ChoiceSet(name)

	if e != nil {
		return nil, e
	}

	if slices.Contains(v.Choices, choice) {
		return v, nil
	}

	return c.patchChoiceSet(v, append(v.Choices, choice))
}
