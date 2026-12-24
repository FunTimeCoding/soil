package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/telemetry/mock_recorder"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/daemon"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/unit/base"
	"go.uber.org/goleak"
	"testing"
)

func TestDaemonLeavesNothingRunning(t *testing.T) {
	before := goleak.IgnoreCurrent()
	d := daemon.New(
		t.Context(),
		base.New(t).Option(),
		logger.New(t.Context()),
		memory.New(),
		mock_recorder.New(),
	)
	workers := d.Workers()

	for _, w := range workers {
		w.Start(t.Context())
	}

	for _, w := range workers {
		w.Close()
	}

	d.Close()
	goleak.VerifyNone(t, before)
}

func TestCloseStopsStartedWorkers(t *testing.T) {
	before := goleak.IgnoreCurrent()
	d := daemon.New(
		t.Context(),
		base.New(t).Option(),
		logger.New(t.Context()),
		memory.New(),
		mock_recorder.New(),
	)

	for _, w := range d.Workers() {
		w.Start(t.Context())
	}

	d.Close()
	goleak.VerifyNone(t, before)
}

func TestWorkersHandGuardsBeforeClock(t *testing.T) {
	workers := base.New(t).Daemon().Workers()
	assert.Count(t, 5, workers)

	for _, w := range workers[:3] {
		_, guard := w.(*peer.Guard)
		assert.True(t, guard)
	}

	for _, w := range workers[3:] {
		_, clock := w.(*operation_clock.Clock)
		assert.True(t, clock)
	}
}

func TestCloseClosesEveryClient(t *testing.T) {
	s := base.New(t)
	s.Daemon().Close()
	assert.Integer(t, 1, s.NationalDatabase.Closed)
	assert.Integer(t, 1, s.SecurityTracker.Closed)
	assert.Integer(t, 1, s.ExtendedTracker.Closed)
}

func TestClockLoadsBothTrackersAtStart(t *testing.T) {
	s := base.New(t)
	s.Started()
	assert.Eventually(
		t,
		func() bool {
			return s.SecurityTracker.Calls() > 0 &&
				s.ExtendedTracker.Calls() > 0
		},
	)
}
