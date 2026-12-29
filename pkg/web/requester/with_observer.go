package requester

import (
	"github.com/funtimecoding/soil/pkg/web/stall_client"
	"github.com/prometheus/client_golang/prometheus"
)

func (r *Requester) WithObserver(o prometheus.ObserverVec) *Requester {
	r.pool.Close()
	r.pool = stall_client.New().Observe(o).Build()
	r.poolClient = r.pool.ExchangeClient()

	return r
}
