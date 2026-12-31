package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/provision/client/mock_client"
	"github.com/funtimecoding/soil/pkg/provision/face"
	"github.com/funtimecoding/soil/pkg/telemetry/mock_recorder"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/daemon"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/unit/base"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"testing"
	"time"
)

func TestDaemonWithAnsibleProbesDaily(t *testing.T) {
	s := base.New(t)
	a := mock_client.New(constant.AnsiblePeer)
	o := s.Option()
	o.Ansible = func() face.Client { return a }
	d := daemon.New(
		t.Context(),
		o,
		logger.New(t.Context()),
		s.Reporter,
		mock_recorder.New(),
	)
	workers := d.Workers()
	assert.Count(t, 8, workers)

	for _, w := range workers[:4] {
		_, guard := w.(*peer.Guard)
		assert.True(t, guard)
	}

	for _, w := range workers[4:] {
		_, clock := w.(*operation_clock.Clock)
		assert.True(t, clock)
	}

	d.Close()
	assert.Integer(t, 1, a.Closed)
}

func TestFeedClockRetriesSoonAfterOutage(t *testing.T) {
	s := base.New(t)
	a := mock_client.New(constant.AnsiblePeer)
	a.Fail(a.PostHostCommand, outage_tester.RefusedDial())
	o := s.Option()
	o.Ansible = func() face.Client { return a }
	d := daemon.New(
		t.Context(),
		o,
		logger.New(t.Context()),
		s.Reporter,
		mock_recorder.New(),
	)
	t.Cleanup(d.Close)
	workers := d.Workers()
	c, okay := workers[len(workers)-1].(*operation_clock.Clock)
	assert.True(t, okay)
	c.Poll(t.Context())
	assert.Duration(t, 5*time.Minute, c.Delay(time.Now()))
}

func TestConcernClockRunsOftenUntilFirstRead(t *testing.T) {
	d := base.New(t).Daemon()
	workers := d.Workers()
	c, okay := workers[len(workers)-1].(*operation_clock.Clock)
	assert.True(t, okay)
	assert.Duration(t, 30*time.Second, c.Delay(time.Now()))
	assert.Integer(t, 2, len(d.ConcernTracker().Report().Unchecked))
	c.Poll(t.Context())
	assert.Duration(t, 5*time.Minute, c.Delay(time.Now()))
	assert.Integer(t, 0, len(d.ConcernTracker().Report().Unchecked))
}
