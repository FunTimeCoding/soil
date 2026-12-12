package log

import (
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/loki_peered"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance"
	"time"
)

func New(
	p *pool.Pool[instance.Instance, *instance.Instance, *loki_peered.Peered],
	clock func() time.Time,
) *Service {
	return &Service{pool: p, clock: clock}
}
