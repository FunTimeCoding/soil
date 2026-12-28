package inspection_observer

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/tool/gopatrold/constant"
	"github.com/funtimecoding/soil/pkg/tool/gopatrold/types/inspection"
	"time"
)

func New(
	round func(context.Context) ([]*inspection.Inspection, []error),
	interval time.Duration,
	l *logger.Logger,
	r face.Reporter,
) *Observer {
	host := []string{constant.HostLabel}
	array := []string{constant.HostLabel, constant.ArrayLabel}
	drive := []string{
		constant.HostLabel,
		constant.DriveLabel,
		constant.ModelLabel,
	}
	result := &Observer{round: round}
	result.reached = description(
		constant.ReachedMetric,
		constant.ReachedHelp,
		host,
	)
	result.required = description(
		constant.RequiredMetric,
		constant.RequiredHelp,
		array,
	)
	result.active = description(
		constant.ActiveMetric,
		constant.ActiveHelp,
		array,
	)
	result.failed = description(
		constant.FailedMetric,
		constant.FailedHelp,
		array,
	)
	result.rebuilding = description(
		constant.RebuildingMetric,
		constant.RebuildingHelp,
		array,
	)
	result.passed = description(
		constant.PassedMetric,
		constant.PassedHelp,
		drive,
	)
	result.temperature = description(
		constant.TemperatureMetric,
		constant.TemperatureHelp,
		drive,
	)
	result.warning = description(
		constant.WarningMetric,
		constant.WarningHelp,
		drive,
	)
	result.spare = description(constant.SpareMetric, constant.SpareHelp, drive)
	result.used = description(constant.UsedMetric, constant.UsedHelp, drive)
	result.media = description(constant.MediaMetric, constant.MediaHelp, drive)
	result.clock = operation_clock.New(
		constant.InspectionPollClock,
		result.tick,
		l,
		r,
		interval,
	)

	return result
}
