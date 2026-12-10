package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/generated/client"
)

type Client interface {
	GetDashboards(x context.Context) ([]client.Dashboard, error)
	GetDashboard(
		x context.Context,
		identifier string,
	) (*client.DashboardDetail, error)
	GetDashboardQueries(
		x context.Context,
		identifier string,
	) ([]client.PanelQuery, error)
	Reachable(x context.Context) error
	Address() string
	Close()
}
