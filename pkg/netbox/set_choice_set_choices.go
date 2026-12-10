package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/choice_set"
)

func (c *Client) SetChoiceSetChoices(
	x context.Context,
	name string,
	choices []string,
) (*choice_set.Set, error) {
	v, e := c.ChoiceSet(x, name)

	if e != nil {
		return nil, e
	}

	return c.patchChoiceSet(x, v, choices)
}
