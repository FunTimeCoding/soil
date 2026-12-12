package alert

import (
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/alertmanager_peered"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/prometheus_peered"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance"
	"time"
)

func New(
	a *pool.Pool[instance.Instance, *instance.Instance, *alertmanager_peered.Peered],
	p *pool.Pool[instance.Instance, *instance.Instance, *prometheus_peered.Peered],
	clock func() time.Time,
	userDetail face.UserDetail,
	known face.KnownUsers,
) *Service {
	return &Service{
		pool:       a,
		prometheus: p,
		clock:      clock,
		userDetail: userDetail,
		known:      known,
	}
}
