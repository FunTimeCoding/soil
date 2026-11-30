package netbox

import "github.com/funtimecoding/soil/pkg/netbox/choice_set"

func (c *Client) SetChoiceSetChoices(
	name string,
	choices []string,
) (*choice_set.Set, error) {
	v, e := c.ChoiceSet(name)

	if e != nil {
		return nil, e
	}

	return c.patchChoiceSet(v, choices)
}
