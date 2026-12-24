package service_tester

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/metric"
	"github.com/funtimecoding/soil/pkg/telemetry/mock_recorder"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/daemon"
)

func (o *Tester) Daemon() *daemon.Daemon {
	o.t.Helper()

	if o.daemon != nil {
		return o.daemon
	}

	o.daemon = daemon.New(
		o.t.Context(),
		o.option,
		logger.New(o.t.Context()),
		o.Reporter,
		mock_recorder.New(),
		metric.New(),
	)
	o.t.Cleanup(o.daemon.Close)

	return o.daemon
}
