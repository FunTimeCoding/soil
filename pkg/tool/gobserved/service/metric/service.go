package metric

import (
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/lifetime_cache"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/prometheus_peered"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/directory"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance"
	"time"
)

type Service struct {
	pool        *pool.Pool[instance.Instance, *instance.Instance, *prometheus_peered.Peered]
	inventory   *instance.Inventory
	source      face.UsageSource
	clock       func() time.Time
	directories *lifetime_cache.Cache[*directory.Directory]
}
