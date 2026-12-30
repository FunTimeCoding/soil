package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/constant"
)

func (d *Daemon) Workers() []face.Worker {
	return []face.Worker{
		d.prometheusGuard,
		operation_clock.New(
			constant.ConcernClock,
			d.overview.Refresh,
			d.logger,
			d.reporter,
			constant.ConcernInterval,
		),
	}
}
