package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/time/daily_time"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/constant"
	"time"
)

func (d *Daemon) Workers() []face.Worker {
	return []face.Worker{
		d.parserGuard,
		d.watcher,
		operation_clock.New(
			constant.RaidClock,
			d.service.GroupRaids,
			d.logger,
			d.reporter,
			constant.RaidInterval,
		).WakeSignal(d.service.EnrichmentSignal()),
		operation_clock.New(
			constant.ReportClock,
			d.service.MakeReports,
			d.logger,
			d.reporter,
			constant.ReportInterval,
		).WakeSignal(d.service.ReportSignal()),
		operation_clock.NewDaily(
			constant.CleanupClock,
			d.service.Cleanup,
			d.logger,
			d.reporter,
			daily_time.New(
				constant.CleanupHour,
				constant.CleanupMinute,
				time.Local,
			)),
	}
}
