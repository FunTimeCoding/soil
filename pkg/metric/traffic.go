package metric

import (
	"github.com/funtimecoding/soil/pkg/metric/traffic_observer"
	"net/http"
)

func (m *Metric) Traffic(h http.Handler) http.Handler {
	m.trafficOnce.Do(func() { m.traffic = traffic_observer.New(m.registry) })

	return m.traffic.Middleware(h)
}
