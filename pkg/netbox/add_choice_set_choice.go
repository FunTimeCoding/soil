package netbox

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
	v, e := c.ChoiceSet(x, name)

	if e != nil {
		return nil, e
	}

	if slices.Contains(v.Choices, choice) {
		return v, nil
	}

	return c.patchChoiceSet(x, v, append(v.Choices, choice))
}
