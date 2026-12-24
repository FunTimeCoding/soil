package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/provision/salt/face"
	"github.com/funtimecoding/soil/pkg/provision/salt/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gosaltd/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"testing"
	"time"
)

func TestStartUpRunWaitsForMasterAndHappensOnce(t *testing.T) {
	c := mock_client.New()
	c.Fail(c.Reachable, outage_tester.RefusedDial())
	_, r := service_tester.New(
		t,
		service_tester.WithMaster(func() face.SaltClient { return c }),
	).Service()
	r.Start(t.Context())
	time.Sleep(2500 * time.Millisecond)
	assert.Integer(t, 0, c.Highstates())
	c.Fail(c.Reachable, nil)
	deadline := time.Now().Add(10 * time.Second)

	for c.Highstates() == 0 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}

	time.Sleep(1500 * time.Millisecond)
	assert.Integer(t, 1, c.Highstates())
}

func TestShutdownDuringOutageWritesNoStartUpRun(t *testing.T) {
	c := mock_client.New()
	c.Fail(c.Reachable, outage_tester.RefusedDial())
	v, r := service_tester.New(
		t,
		service_tester.WithMaster(func() face.SaltClient { return c }),
	).Service()
	r.Start(t.Context())
	time.Sleep(1500 * time.Millisecond)
	r.Close()
	<-r.Finished()
	runs, e := v.Recent(t.Context(), 10)
	assert.NoError(t, e)
	assert.Count(t, 0, runs)
}
