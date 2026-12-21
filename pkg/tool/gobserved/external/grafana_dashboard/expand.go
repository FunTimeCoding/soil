package grafana_dashboard

import (
	"github.com/funtimecoding/soil/pkg/errors/not_configured"
	"github.com/funtimecoding/soil/pkg/grafana/request"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/dashboard"
)

func Expand(
	d *dashboard.Dashboard,
	sources map[string]*request.Datasource,
) (*request.Dashboard, error) {
	result := request.NewDashboard(
		d.Identifier,
		d.Title,
		constant.Timezone,
		constant.Refresh,
		constant.SchemaVersion,
	)
	result.Tags = []string{constant.DashboardTag}
	places := positions(d.Panels)

	for i, p := range d.Panels {
		kind := sourceType(p.Kind())
		s, okay := sources[kind]

		if !okay {
			return nil, not_configured.Format(
				"grafana has no %s datasource: dashboard %s",
				kind,
				d.Identifier,
			)
		}

		result.Panels = append(result.Panels, newPanel(i+1, p, places[i], s))
	}

	return result, nil
}
