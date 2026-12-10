package service_tester

import (
	"github.com/funtimecoding/soil/pkg/assert/fixture"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	grafanaConstant "github.com/funtimecoding/soil/pkg/grafana/constant"
	"github.com/funtimecoding/soil/pkg/grafana/mock_client"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance/grafana_connection"
	"testing"
)

func New(t *testing.T) *Tester {
	t.Helper()
	c := mock_client.New()
	c.AddDatasource(
		constant.FixturePrometheus,
		grafanaConstant.PrometheusType,
		true,
	)
	c.AddDatasource(constant.FixtureLoki, grafanaConstant.LokiType, false)
	g := grafana_connection.New(fixture.Path(systemConstant.GrafanaPath))
	g.Owned = true

	return &Tester{t: t, Client: c, Reporter: memory.New(), Grafana: g}
}
