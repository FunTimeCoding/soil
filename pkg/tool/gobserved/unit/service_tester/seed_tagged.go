package service_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	grafanaConstant "github.com/funtimecoding/soil/pkg/grafana/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
)

func (o *Tester) SeedTagged(identifier string) {
	o.t.Helper()
	assert.FatalOnError(
		o.t,
		o.Client.SaveDashboard(
			o.t.Context(),
			map[string]any{
				grafanaConstant.IdentifierKey: identifier,
				grafanaConstant.TitleKey:      identifier,
				grafanaConstant.TagsKey:       []string{constant.DashboardTag},
			},
			"",
		),
	)
}
