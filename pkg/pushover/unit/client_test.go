package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/pushover"
	"github.com/funtimecoding/soil/pkg/pushover/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"testing"
)

func TestSendPostsWithPriority(t *testing.T) {
	s := upstream_server.New(t)
	c := pushover.New(
		locator.NewOrigin(s.URL).Base(constant.Base),
		"alfa",
		"bravo",
	).WithPriority(1)
	defer c.Close()
	assert.NoError(t, c.Send(t.Context(), "charlie"))
	assert.String(t, "/1/messages.json", s.Last().URL.Path)
	assert.String(
		t,
		`{"user":"alfa","token":"bravo","message":"charlie","priority":1}`,
		s.LastBody(),
	)
}

func TestReachableReadsLimits(t *testing.T) {
	s := upstream_server.New(t)
	c := pushover.New(
		locator.NewOrigin(s.URL).Base(constant.Base),
		"alfa",
		"bravo",
	)
	defer c.Close()
	assert.NoError(t, c.Reachable(t.Context()))
	assert.String(t, "/1/apps/limits.json", s.Last().URL.Path)
	assert.String(t, "bravo", s.Last().URL.Query().Get(constant.TokenParameter))
	assert.Integer(t, 1, s.Count())
}

func TestReachableFailsOnRefusal(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusUnauthorized),
	)
	c := pushover.New(
		locator.NewOrigin(s.URL).Base(constant.Base),
		"alfa",
		"bravo",
	)
	defer c.Close()
	assert.Error(t, c.Reachable(t.Context()))
}

func TestAddressIsHostAndPort(t *testing.T) {
	s := upstream_server.New(t)
	c := pushover.New(
		locator.NewOrigin(s.URL).Base(constant.Base),
		"alfa",
		"bravo",
	)
	defer c.Close()
	host, port := upstream_server.HostPort(t, s.URL)
	assert.String(t, locator.New(host).Port(port).Address(), c.Address())
}
