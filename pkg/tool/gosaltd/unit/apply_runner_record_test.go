package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	provisionConstant "github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/salt"
	"github.com/funtimecoding/soil/pkg/provision/salt/face"
	"github.com/funtimecoding/soil/pkg/provision/salt/salt_server"
	"github.com/funtimecoding/soil/pkg/tool/gosaltd/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"testing"
	"time"
)

func TestRunOutlivingItsRunnerKeepsItsRecord(t *testing.T) {
	m := salt_server.New(t, "bravo")
	m.HoldFunction(provisionConstant.SaltHighstate)
	host, port := upstream_server.HostPort(t, m.URL)
	v, r := service_tester.New(
		t,
		service_tester.WithMaster(
			func() face.SaltClient {
				return salt.New(
					host,
					port,
					"alfa",
					"bravo",
					salt.WithInsecure(),
				)
			},
		),
	).Service()
	x, cancel := context.WithCancel(t.Context())
	r.Start(x)

	select {
	case <-m.Holding():
	case <-time.After(10 * time.Second):
		t.Fatal("no highstate reached the master")
	}

	cancel()
	m.Release()

	select {
	case <-r.Finished():
	case <-time.After(10 * time.Second):
		t.Fatal("the runner did not finish after its highstate")
	}

	runs, e := v.Recent(t.Context(), 10)
	assert.NoError(t, e)
	assert.Count(t, 1, runs)
	assert.String(t, "error", runs[0].Status)
	assert.StringContains(t, "500", runs[0].ErrorOutput)
}
