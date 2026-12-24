package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/face"
	provisionConstant "github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/salt/salt_server"
	"github.com/funtimecoding/soil/pkg/tool/gosaltd/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosaltd/worker/apply_runner"
	"reflect"
	"testing"
	"time"
)

func TestRunnerImplementsDrainer(t *testing.T) {
	assert.True(
		t,
		reflect.TypeFor[*apply_runner.Runner]().Implements(
			reflect.TypeFor[face.Drainer](),
		),
	)
}

func TestCloseWaitsForKeyAcceptInFlight(t *testing.T) {
	m := salt_server.New(t, "bravo")
	m.Pend("charlie")
	m.HoldFunction(provisionConstant.SaltKeyAccept)
	r := service_tester.KeySyncRunner(t, m)
	r.Start(t.Context())

	select {
	case <-m.Holding():
	case <-time.After(10 * time.Second):
		t.Fatal("no key accept reached the master")
	}

	closed := make(chan struct{})
	go func() {
		r.Close()
		close(closed)
	}()

	select {
	case <-closed:
		m.Release()
		t.Fatal("close returned with a key accept in flight")
	case <-time.After(200 * time.Millisecond):
	}

	m.Release()

	select {
	case <-closed:
	case <-time.After(10 * time.Second):
		t.Fatal("close did not return after the key accept finished")
	}

	assert.Strings(t, []string{"charlie"}, m.Accepted())
}

func TestCloseAbandonsHeldKeyListing(t *testing.T) {
	m := salt_server.New(t, "bravo")
	m.HoldKeys()
	r := service_tester.KeySyncRunner(t, m)
	r.Start(t.Context())

	select {
	case <-m.Holding():
	case <-time.After(10 * time.Second):
		t.Fatal("no key sync reached the master")
	}

	closed := make(chan struct{})
	go func() {
		r.Close()
		close(closed)
	}()

	select {
	case <-closed:
	case <-time.After(5 * time.Second):
		m.Release()
		t.Fatal("close waited on a held key listing")
	}

	m.Release()
}
