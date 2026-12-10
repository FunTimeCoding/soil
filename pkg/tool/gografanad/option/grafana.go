package option

import (
	"github.com/funtimecoding/soil/pkg/grafana/face"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/types/dashboard"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/option"
)

type Grafana struct {
	option.Web
	Metric     option.Web
	Locator    *locator.Locator
	Dashboards []*dashboard.Dashboard
	Client     func() face.GrafanaClient
}
