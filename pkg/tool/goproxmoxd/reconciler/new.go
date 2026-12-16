package reconciler

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/service"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/types/instance"
	"github.com/funtimecoding/soil/pkg/worker"
	"time"
)

func New(
	v *service.Service,
	i *instance.Inventory,
	interval time.Duration,
	l *logger.Logger,
	r face.Reporter,
) *Reconciler {
	result := &Reconciler{
		service:   v,
		inventory: i,
		logger:    l,
		reporter:  r,
	}
	result.clock = worker.New(result.tick, l, r, interval)

	return result
}
