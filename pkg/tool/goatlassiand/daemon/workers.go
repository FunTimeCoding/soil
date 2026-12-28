package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/constant"
)

func (d *Daemon) Workers() []face.Worker {
	return []face.Worker{
		d.jiraGuard,
		d.confluenceGuard,
		operation_clock.New(
			constant.PlateRefreshClock,
			d.service.RefreshPlate,
			d.logger,
			d.reporter,
			constant.PollInterval),
	}
}
