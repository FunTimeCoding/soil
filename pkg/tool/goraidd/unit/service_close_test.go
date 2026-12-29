package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/folder_watcher"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/unit/service_tester"
	"go.uber.org/goleak"
	"testing"
)

func TestDaemonClosesWhatItBuilt(t *testing.T) {
	s := service_tester.New(t)
	d := s.Daemon()
	d.Close()
	d.Close()
	assert.Integer(t, 1, s.Parser.Closed)
}

func TestDaemonHandsOutItsGuardWatcherAndClocks(t *testing.T) {
	workers := service_tester.New(t).Daemon().Workers()
	assert.Count(t, 5, workers)
	_, guard := workers[0].(*peer.Guard)
	assert.True(t, guard)
	_, watcher := workers[1].(*folder_watcher.Watcher)
	assert.True(t, watcher)
	_, clock := workers[2].(*operation_clock.Clock)
	assert.True(t, clock)

	for _, w := range workers[3:] {
		_, okay := w.(*operation_clock.Clock)
		assert.True(t, okay)
	}
}

func TestDaemonLeavesNothingRunning(t *testing.T) {
	before := goleak.IgnoreCurrent()
	d := service_tester.New(t).Daemon()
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
