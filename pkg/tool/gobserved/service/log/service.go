package log

import (
	"github.com/funtimecoding/soil/pkg/inventory/instance_client"
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance"
	"time"
)

type Service struct {
	pool  *pool.Pool[observability_instance.Instance, *observability_instance.Instance, *instance_client.Client[face.LokiClient]]
	clock func() time.Time
}
