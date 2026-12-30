package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/external/cluster_client"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/types/port_forward"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/worker/forward_supervisor"
	"go.uber.org/goleak"
	"testing"
)

func TestDaemonClosesTwice(t *testing.T) {
	d := service_tester.New(
		t,
		service_tester.WithClusters(map[string]*cluster_client.Client{}),
	).Daemon()
	d.Close()
	d.Close()
}

func TestDaemonAnswersWhetherItHasClusters(t *testing.T) {
	assert.True(t, service_tester.New(t).Daemon().HasClusters())
	assert.False(
		t,
		service_tester.New(
			t,
			service_tester.WithClusters(map[string]*cluster_client.Client{}),
		).Daemon().HasClusters(),
	)
}

func TestDaemonHandsGuardsThenClockThenForwardsToLifecycle(t *testing.T) {
	a := service_tester.New(t)
	workers := service_tester.New(
		t,
		service_tester.WithClusters(
			map[string]*cluster_client.Client{
				"test":     a.Cluster,
				"november": a.Cluster,
			},
		),
	).Daemon().Workers()
	assert.Count(t, 4, workers)
	_, first := workers[0].(*peer.Guard)
	assert.True(t, first)
	_, second := workers[1].(*peer.Guard)
	assert.True(t, second)
	_, applications := workers[2].(*operation_clock.Clock)
	assert.True(t, applications)
	_, forwards := workers[3].(*forward_supervisor.Supervisor)
	assert.True(t, forwards)
}

func TestDaemonLeavesNothingRunning(t *testing.T) {
	a := service_tester.New(t)
	s := service_tester.New(
		t,
		service_tester.WithClusters(
			map[string]*cluster_client.Client{
				"test":     a.Cluster,
				"november": a.Cluster,
			},
		),
	)
	before := goleak.IgnoreCurrent()
	d := s.Daemon()
	workers := d.Workers()

	for _, w := range workers {
		w.Start(t.Context())
	}

	f := port_forward.New("pod-golf-8080", "pod/golf", "default", 8080, 80)
	workers[len(workers)-1].(*forward_supervisor.Supervisor).Launch(
		f,
		func() { <-f.Stopping() },
	)

	for _, w := range workers {
		w.Close()
	}

	d.Close()
	goleak.VerifyNone(t, before)
}
