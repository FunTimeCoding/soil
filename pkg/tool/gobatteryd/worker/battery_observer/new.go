package battery_observer

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/tool/gobatteryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobatteryd/types/poll"
	"github.com/prometheus/client_golang/prometheus"
	"time"
)

func New(
	read func(context.Context) *poll.Poll,
	interval time.Duration,
	l *logger.Logger,
	r face.Reporter,
) *Observer {
	battery := []string{constant.ServerLabel, constant.BatteryLabel}
	result := &Observer{
		read:     read,
		measures: map[string]*prometheus.Desc{},
		status: prometheus.NewDesc(
			constant.StatusMetric,
			constant.StatusHelp,
			append(battery, constant.FlagLabel),
			nil,
		),
		information: prometheus.NewDesc(
			constant.InformationMetric,
			constant.InformationHelp,
			append(
				battery,
				constant.ModelLabel,
				constant.ManufacturerLabel,
				constant.SerialLabel,
			),
			nil,
		),
		attached: prometheus.NewDesc(
			constant.AttachedMetric,
			constant.AttachedHelp,
			battery,
			nil,
		),
		driver: prometheus.NewDesc(
			constant.DriverMetric,
			constant.DriverHelp,
			battery,
			nil,
		),
		reachable: prometheus.NewDesc(
			constant.ReachableMetric,
			constant.ReachableHelp,
			[]string{constant.ServerLabel},
			nil,
		),
	}

	for _, m := range constant.Measures {
		result.measures[m.Variable] = prometheus.NewDesc(
			m.Name,
			m.Help,
			battery,
			nil,
		)
	}

	result.clock = operation_clock.New(
		constant.BatteryPollClock,
		result.tick,
		l,
		r,
		interval,
	)

	return result
}
