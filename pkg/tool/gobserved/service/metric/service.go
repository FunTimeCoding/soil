package metric

import (
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/prometheus_peered"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance"
	"time"
)

type Service struct {
	pool  *pool.Pool[instance.Instance, *instance.Instance, *prometheus_peered.Peered]
	clock func() time.Time
}
