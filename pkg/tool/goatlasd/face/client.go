package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/client"
	"time"
)

type Client interface {
	face.Reachable
	Address() string
	ListWorkloads(
		x context.Context,
		place string,
		source string,
		packageName string,
	) ([]client.Workload, error)
	ListHosts(x context.Context) ([]client.Host, error)
	ListLeases(
		x context.Context,
		place string,
		unclaimed bool,
	) ([]client.Lease, error)
	ListPowerStates(x context.Context) ([]client.PowerState, error)
	ListDependencies(
		x context.Context,
		place string,
	) ([]client.Dependency, error)
	AnnouncePowerState(
		x context.Context,
		place string,
		state string,
		since time.Time,
	) error
	Close()
}
