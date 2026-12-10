package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
)

type Client interface {
	GetDashboards(
		x context.Context,
		instance string,
	) ([]client.Dashboard, error)
	GetDashboard(
		x context.Context,
		instance string,
		identifier string,
	) (*client.DashboardDetail, error)
	GetDashboardQueries(
		x context.Context,
		instance string,
		identifier string,
	) ([]client.PanelQuery, error)
	GetDashboardExport(
		x context.Context,
		instance string,
		identifier string,
	) (*client.Export, error)
	Reachable(x context.Context) error
	Address() string
	Close()
}
