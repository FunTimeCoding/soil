package refusing_source

import "github.com/funtimecoding/soil/pkg/netbox/choice_set"

func (c *Client) RemoveChoiceSetChoice(
	_ string,
	_ string,
) (*choice_set.Set, error) {
	return nil, c.refusal
}
