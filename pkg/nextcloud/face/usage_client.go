package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/nextcloud/usage"
)

type UsageClient interface {
	Fetch(x context.Context) (*usage.Usage, error)
	Reachable(x context.Context) error
	Close()
}
