package success_collector

import (
	"github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/store"
	"github.com/prometheus/client_golang/prometheus"
)

func New(
	s *store.Store,
	scopes func() []string,
) *Collector {
	return &Collector{
		store:  s,
		scopes: scopes,
		last: prometheus.NewDesc(
			constant.LastSuccessMetric,
			constant.LastSuccessHelp,
			[]string{constant.ScopeLabel},
			nil,
		),
	}
}
