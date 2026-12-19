package daemon

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/option"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/server"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/service"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/store"
)

func New(
	x context.Context,
	o *option.Flight,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
) *Daemon {
	d := relational.Open(l, o.PostgresLocator, o.LitePath)
	migrate.AutoMigrate(d)
	v := service.New(
		store.New(d),
		l,
		o.Predicate,
		o.Retention,
		o.Clock,
		o.Command,
		o.Stream,
	)
	result := &Daemon{
		database: d,
		service:  v,
		clocks: []*operation_clock.Clock{
			operation_clock.New(v.CaptureStream, l, r, constant.StreamPause),
			operation_clock.New(
				v.SampleBluetooth,
				l,
				r,
				constant.BluetoothInterval,
			),
			operation_clock.New(v.Prune, l, r, constant.PruneInterval),
		},
	}

	if v.WirelessAvailable(x) {
		result.clocks = append(
			result.clocks,
			operation_clock.New(
				v.SampleWireless,
				l,
				r,
				constant.WirelessInterval,
			),
		)
	} else {
		l.Structured(
			"wireless collector disabled",
			"reason",
			"wdutil requires passwordless sudo",
		)
	}

	result.server = server.New(result.service, r, t)

	return result
}
