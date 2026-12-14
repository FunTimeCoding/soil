package alert_tester

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/mock_client"
	lokiMock "github.com/funtimecoding/soil/pkg/prometheus/loki/mock_client"
	prometheusMock "github.com/funtimecoding/soil/pkg/prometheus/mock_client"
)

func WithInstances(names ...string) Option {
	return func(o *Tester) {
		o.instances = map[string]*Clients{}

		for _, n := range names {
			o.instances[n] = &Clients{
				Alertmanager: mock_client.New(),
				Prometheus:   prometheusMock.New(),
				Loki:         lokiMock.New(),
			}
		}
	}
}
