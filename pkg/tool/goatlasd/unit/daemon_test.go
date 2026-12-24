package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/telemetry/mock_recorder"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/daemon"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/service_tester"
	"github.com/prometheus/client_golang/prometheus"
	"go.uber.org/goleak"
	"testing"
)

func TestDaemonHandsOutItsGuardsThenItsClock(t *testing.T) {
	assert.Count(t, 7, base.New(t).Daemon().Workers())
}

func TestDaemonLeavesNothingRunning(t *testing.T) {
	o := service_tester.New(t).Option
	before := goleak.IgnoreCurrent()
	d := daemon.New(
		t.Context(),
		o,
		logger.New(context.Background()),
		memory.New(),
		mock_recorder.New(),
		prometheus.NewRegistry(),
	)
	workers := d.Workers()

	for _, w := range workers {
		w.Start(t.Context())
	}

	for _, w := range workers {
		w.Close()
	}

	d.Close()
	d.Close()
	goleak.VerifyNone(t, before)
}
