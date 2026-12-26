package metric

import (
	"github.com/funtimecoding/soil/pkg/inventory/instance_client"
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	prometheusFace "github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/metric/lifetime_cache"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/directory"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance"
	"time"
)

type Service struct {
	pool        *pool.Pool[observability_instance.Instance, *observability_instance.Instance, *instance_client.Client[prometheusFace.PrometheusClient]]
	inventory   *observability_instance.Inventory
	source      face.UsageSource
	clock       func() time.Time
	directories *lifetime_cache.Cache[*directory.Directory]
}
