package dashboard_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	grafanaConstant "github.com/funtimecoding/soil/pkg/grafana/constant"
	"github.com/funtimecoding/soil/pkg/grafana/request"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/external/grafana_dashboard"
)

func (o *Tester) Model(identifier string) *request.Dashboard {
	o.t.Helper()
	result, e := grafana_dashboard.Expand(
		o.Dashboard(identifier),
		map[string]*request.Datasource{
			grafanaConstant.PrometheusType: request.NewDatasource(
				grafanaConstant.PrometheusType,
				constant.FixturePrometheus,
			),
			grafanaConstant.LokiType: request.NewDatasource(
				grafanaConstant.LokiType,
				constant.FixtureLoki,
			),
		},
	)
	assert.NoError(o.t, e)

	return result
}
