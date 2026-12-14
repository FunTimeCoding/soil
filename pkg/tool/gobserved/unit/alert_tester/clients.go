package alert_tester

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/mock_client"
	lokiMock "github.com/funtimecoding/soil/pkg/prometheus/loki/mock_client"
	prometheusMock "github.com/funtimecoding/soil/pkg/prometheus/mock_client"
)

type Clients struct {
	Alertmanager *mock_client.Client
	Prometheus   *prometheusMock.Client
	Loki         *lokiMock.Client
}
