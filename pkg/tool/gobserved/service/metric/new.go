package metric

import (
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/lifetime_cache"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/prometheus_peered"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/directory"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance"
	"time"
)

func New(
	p *pool.Pool[instance.Instance, *instance.Instance, *prometheus_peered.Peered],
	i *instance.Inventory,
	source face.UsageSource,
	clock func() time.Time,
) *Service {
	return &Service{
		pool:      p,
		inventory: i,
		source:    source,
		clock:     clock,
		directories: lifetime_cache.New[*directory.Directory](
			constant.DirectoryLifetime,
			clock,
		),
	}
}
