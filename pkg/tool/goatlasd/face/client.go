package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/dependency_filter"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/lease_filter"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/workload_filter"
	"time"
)

type Client interface {
	face.Reachable
	Address() string
	ListWorkloads(
		x context.Context,
		f *workload_filter.Filter,
	) ([]client.Workload, error)
	ListHosts(x context.Context) ([]client.Host, error)
	ListLeases(
		x context.Context,
		f *lease_filter.Filter,
	) ([]client.Lease, error)
	ListPowerStates(x context.Context) ([]client.PowerState, error)
	ListDependencies(
		x context.Context,
		f *dependency_filter.Filter,
	) ([]client.Dependency, error)
	ListCertificateEndpoints(
		x context.Context,
	) ([]client.CertificateEndpoint, error)
	AnnouncePowerState(
		x context.Context,
		host string,
		state string,
		startTime time.Time,
	) error
	Close()
}
