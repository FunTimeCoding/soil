package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/option"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/unit/service_tester"
	"go.uber.org/goleak"
	"testing"
)

func TestOption(t *testing.T) {
	assert.NotNil(t, option.New())
}

func TestDaemonClosesItsConnections(t *testing.T) {
	s := base.New(t, service_tester.WithInstances("alfa", "bravo"))
	before := goleak.IgnoreCurrent()
	s.Daemon().Close()
	goleak.VerifyNone(t, before)
}

func TestDaemonPrunerLeavesNothingRunning(t *testing.T) {
	s := base.New(t, service_tester.WithInstances("alfa", "bravo"))
	before := goleak.IgnoreCurrent()
	d := s.Daemon()
	workers := d.Workers()
	assert.Count(t, 1, workers)

	for _, w := range workers {
		w.Start(t.Context())
	}

	for _, w := range workers {
		w.Close()
	}

	d.Close()
	goleak.VerifyNone(t, before)
}
