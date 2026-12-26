package service_tester

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/grafana/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/dashboard"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance/grafana_connection"
	"testing"
)

type Tester struct {
	t        *testing.T
	Client   *mock_client.Client
	Reporter *memory.Memory
	Grafana  *grafana_connection.Connection
	Instance *observability_instance.Instance
	service  *dashboard.Service
}
