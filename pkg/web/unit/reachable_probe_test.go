package unit

import (
	"context"
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/connection"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"github.com/funtimecoding/soil/pkg/web/reachable_probe"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
	"github.com/funtimecoding/soil/pkg/web/unit/guarded_server"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"testing"
)

func TestProbeReachesGuardedDaemon(t *testing.T) {
	s := guarded_server.New(t)
	r := requester.New(locator.NewOrigin(s.URL)).
		WithClient(s.Client()).
		WithAuthorizer(bearer.New("alfa"))
	t.Cleanup(r.Close)
	assert.FatalOnError(t, reachable_probe.Probe(context.Background(), r))
}

func TestProbeFailsOnWrongToken(t *testing.T) {
	s := guarded_server.New(t)
	r := requester.New(locator.NewOrigin(s.URL)).
		WithClient(s.Client()).
		WithAuthorizer(bearer.New("bravo"))
	t.Cleanup(r.Close)
	e := reachable_probe.Probe(context.Background(), r)
	assert.True(t, e != nil)
	assert.StringContains(t, "401", e.Error())
}

func TestProbeFailsWithoutToken(t *testing.T) {
	s := guarded_server.New(t)
	r := requester.New(locator.NewOrigin(s.URL)).WithClient(s.Client())
	t.Cleanup(r.Close)
	assert.True(t, reachable_probe.Probe(context.Background(), r) != nil)
}

func TestProbeAsksOnceWhenUnavailable(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusServiceUnavailable),
	)
	r := requester.New(locator.NewOrigin(s.URL))
	t.Cleanup(r.Close)
	e := reachable_probe.Probe(context.Background(), r)
	assert.True(t, unavailable.Is(e))
	assert.Integer(t, 1, s.Count())
}

func TestProbeClassifiesRefusedDial(t *testing.T) {
	r := requester.New(locator.NewOrigin(outage_tester.New(t).RefusedAddress()))
	t.Cleanup(r.Close)
	var f *connection.Failure
	assert.True(
		t,
		errors.As(reachable_probe.Probe(context.Background(), r), &f),
	)
}
