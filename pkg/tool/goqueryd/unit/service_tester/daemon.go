package service_tester

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/telemetry/mock_recorder"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/daemon"
	"github.com/prometheus/client_golang/prometheus"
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
		prometheus.NewRegistry(),
	)
	o.t.Cleanup(o.daemon.Close)

	return o.daemon
}
