package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
)

func (d *Daemon) Workers() []face.Worker {
	var result []face.Worker

	if d.directoryGuard != nil {
		result = append(result, d.directoryGuard)
	}

	return append(
		result,
		operation_clock.New(
			constant.CleanupClock,
			d.service.Clean,
			d.logger,
			d.reporter,
			constant.CleanInterval),
	)
}
