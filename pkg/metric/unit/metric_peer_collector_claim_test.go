package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/metric/peer_collector"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/peer/unit/switchable_peer"
	"testing"
)

func TestPeerCollectorClaimsItsGuards(t *testing.T) {
	r := memory.New()
	g := peer.New(
		"oscar",
		"http://server.test:8080",
		switchable_peer.New(),
		logger.New(context.Background()),
		r,
	)
	defer g.Close()
	peer_collector.New([]face.Worker{g})
	e := g.Do(
		t.Context(),
		func(context.Context) error { return not_found.New("model", "alfa") },
	)
	assert.True(t, not_found.Is(e))
	assert.Count(t, 0, r.Events())
}
