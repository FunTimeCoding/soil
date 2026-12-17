package downstream_function

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/types/change"
)

type DownstreamFunction func(x context.Context, c *change.Change) error
