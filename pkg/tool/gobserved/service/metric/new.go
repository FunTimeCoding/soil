package metric

import (
	"github.com/funtimecoding/soil/pkg/inventory/instance_client"
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	prometheusFace "github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/metric/lifetime_cache"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/directory"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance"
	"time"
)

func New(
	p *pool.Pool[instance.Instance, *instance.Instance, *instance_client.Client[prometheusFace.PrometheusClient]],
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
