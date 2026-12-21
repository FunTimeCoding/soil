package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/chat/unit/discord_client_tester"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"testing"
)

func TestCancelledCallerNeverReachesDiscord(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(`{"id":"7","username":"bravo"}`),
	)
	x, cancel := context.WithCancel(t.Context())
	cancel()
	_, e := discord_client_tester.New(t).Client(s.URL).Me(x)
	assert.Error(t, e)
	assert.Integer(t, 0, s.Count())
}
