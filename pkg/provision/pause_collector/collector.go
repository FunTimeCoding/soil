package pause_collector

import (
	"github.com/funtimecoding/soil/pkg/provision/face"
	"github.com/prometheus/client_golang/prometheus"
)

type Collector struct {
	pauser face.Pauser
	paused *prometheus.Desc
	start  *prometheus.Desc
	end    *prometheus.Desc
}
