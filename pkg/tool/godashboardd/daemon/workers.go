package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/constant"
)

func (d *Daemon) Workers() []face.Worker {
	result := []face.Worker{d.prometheusGuard}

	if d.argocdGuard != nil {
		result = append(result, d.argocdGuard)
	}

	if d.usageGuard != nil {
		result = append(result, d.usageGuard)
	}

	return append(
		result,
		operation_clock.New(
			constant.RefreshClock,
			d.service.Refresh,
			d.logger,
			d.reporter,
			constant.RefreshInterval),
		operation_clock.New(
			constant.ConcernClock,
			d.overview.Refresh,
			d.logger,
			d.reporter,
			constant.ConcernInterval),
	)
}
