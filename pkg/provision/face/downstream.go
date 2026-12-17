package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/types/change"
)

type Downstream interface {
	PostTrigger(x context.Context, c *change.Change) error
}
