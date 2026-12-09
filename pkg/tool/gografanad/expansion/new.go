package expansion

import (
	"github.com/funtimecoding/soil/pkg/errors/not_configured"
	"github.com/funtimecoding/soil/pkg/grafana/request"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/constant"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/types/dashboard"
)

func New(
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
