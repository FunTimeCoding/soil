package service_tester

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	grafanaConstant "github.com/funtimecoding/soil/pkg/grafana/constant"
	"github.com/funtimecoding/soil/pkg/grafana/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/constant"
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

	return &Tester{t: t, Client: c, Reporter: memory.New()}
}
