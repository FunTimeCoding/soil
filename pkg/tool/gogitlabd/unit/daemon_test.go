package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/unit/service_tester"
	"go.uber.org/goleak"
	"testing"
)

func TestClosingDaemonClosesEveryInstanceClient(t *testing.T) {
	s := base.New(
		t,
		service_tester.WithInstances(
			constant.FixtureInstance,
			constant.FixtureOtherInstance,
		),
	)
	s.Daemon().Close()
	assert.Integer(t, 1, s.Alfa().Closed)
	assert.Integer(t, 1, s.Bravo().Closed)
}

func TestDaemonHandsItsGuardsAndThenItsClocksToLifecycle(t *testing.T) {
	s := base.New(
		t,
		service_tester.WithInstances(
			constant.FixtureInstance,
			constant.FixtureOtherInstance,
		),
	)
	assert.Count(t, 4, s.Daemon().Workers())
}

func TestDaemonMergesOnlyWithLabelConfigured(t *testing.T) {
	assert.Count(t, 3, base.New(t).Daemon().Workers())
	w := base.New(
		t,
		service_tester.WithMergeLabel(constant.FixtureMergeLabel),
	).Daemon().Workers()
	assert.Count(t, 4, w)
	k, okay := w[3].(*operation_clock.Clock)
	assert.True(t, okay)

	if okay {
		assert.String(t, "delayed_merge", k.Name())
	}
}

func TestDaemonClosesItsClockAfterLifecycleDid(t *testing.T) {
	d := base.New(t).Daemon()
	w := d.Workers()
	w[len(w)-1].Close()
	d.Close()
}

func TestDaemonLeavesNothingRunning(t *testing.T) {
	s := base.New(
		t,
		service_tester.WithInstances(
			constant.FixtureInstance,
			constant.FixtureOtherInstance,
		),
	)
	before := goleak.IgnoreCurrent()
	d := s.Daemon()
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
