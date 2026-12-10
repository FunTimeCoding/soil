package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/grafana/dashboard"
	"github.com/funtimecoding/soil/pkg/grafana/datasource"
	"github.com/grafana/grafana-openapi-client-go/models"
)

type GrafanaClient interface {
	Dashboards(x context.Context) ([]*dashboard.Dashboard, error)
	Dashboard(x context.Context, identifier string) (*dashboard.Dashboard, error)
	AccountName(x context.Context) (string, error)
	SaveDashboard(x context.Context, model any) error
	DeleteDashboard(x context.Context, identifier string) error
	SetHomeDashboard(x context.Context, identifier string) error
	Datasources(x context.Context) ([]*datasource.Datasource, error)
	Folders(x context.Context) ([]*models.FolderSearchHit, error)
	Home(x context.Context) (*models.GetHomeDashboardResponse, error)
	Search(x context.Context) (models.HitList, error)
	Reachable(x context.Context) error
}
