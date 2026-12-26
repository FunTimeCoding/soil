package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/habitica"
	"github.com/funtimecoding/soil/pkg/habitica/face"
	"github.com/funtimecoding/soil/pkg/habitica/mock_client"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"testing"
)

func TestHabiticaClientAndItsMockShareFace(t *testing.T) {
	c := habitica.New(
		locator.New("habitica.example"),
		"alfa-user",
		"bravo-token",
	)
	defer c.Close()
	m := mock_client.New()
	faces := []face.HabiticaClient{c, m}
	assert.Count(t, 2, faces)
}

func TestRefusedUserReadReturnsError(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusUnauthorized),
		upstream_server.WithAnswer(
			`{"success":false,"error":"NotAuthorized","message":"token expired"}`,
		),
	)
	c := habitica.New(locator.NewOrigin(s.URL), "alfa-user", "bravo-token")
	defer c.Close()
	g, e := c.UserGear(t.Context())
	assert.True(t, unexpected.Is(e))
	assert.Nil(t, g)
	v, f := c.UserStats(t.Context())
	assert.True(t, unexpected.Is(f))
	assert.Nil(t, v)
	assert.True(t, unexpected.Is(c.Reachable(t.Context())))
}

func TestCancelledCallerNeverReachesHabitica(t *testing.T) {
	s := upstream_server.New(t, upstream_server.WithAnswer(`{"success":true}`))
	c := habitica.New(locator.NewOrigin(s.URL), "alfa-user", "bravo-token")
	defer c.Close()
	x, cancel := context.WithCancel(t.Context())
	cancel()
	_, e := c.UserStats(x)
	assert.ErrorIs(t, e, context.Canceled)
	assert.Integer(t, 0, s.Count())
}
