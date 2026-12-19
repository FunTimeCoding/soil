package observer_tester

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/service"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/worker/alert_observer"
	"github.com/prometheus/client_golang/prometheus"
	"testing"
)

type Tester struct {
	Service      *service.Service
	Observer     *alert_observer.Observer
	Alertmanager *mock_client.Client
	Reporter     *memory.Memory
	Registry     *prometheus.Registry
	Path         string
	t            *testing.T
}
