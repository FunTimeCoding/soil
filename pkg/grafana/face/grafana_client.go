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
	SaveDashboard(x context.Context, model any, folder string) error
	DeleteDashboard(x context.Context, identifier string) error
	SetHomeDashboard(x context.Context, identifier string) error
	HomeDashboard(x context.Context) (string, error)
	Datasources(x context.Context) ([]*datasource.Datasource, error)
	Folders(x context.Context) ([]*models.FolderSearchHit, error)
	CreateFolder(x context.Context, title string) (string, error)
	Search(x context.Context) (models.HitList, error)
	Reachable(x context.Context) error
}
