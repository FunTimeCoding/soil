package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/generated/client"
)

type Client interface {
	GetConcernStatistic(x context.Context) (*client.ConcernStatistic, error)
	Reachable(x context.Context) error
	Address() string
	Close()
}
