package refusing_source

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/choice_set"
)

func (c *Client) RemoveChoiceSetChoice(
	_ context.Context,
	_ string,
	_ string,
) (*choice_set.Set, error) {
	return nil, c.refusal
}
