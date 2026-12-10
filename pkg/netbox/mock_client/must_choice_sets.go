package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/choice_set"
)

func (c *Client) MustChoiceSets(x context.Context) []*choice_set.Set {
	result, e := c.ChoiceSets(x)
	errors.PanicOnError(e)

	return result
}
