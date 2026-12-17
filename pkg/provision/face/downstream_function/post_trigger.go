package downstream_function

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/types/change"
)

func (f DownstreamFunction) PostTrigger(
	x context.Context,
	c *change.Change,
) error {
	return f(x, c)
}
