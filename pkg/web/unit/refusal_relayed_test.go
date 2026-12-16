package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/relayed"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/web/refusal"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"testing"
)

func TestRefusalRelaysDaemonGatewayAnswers(t *testing.T) {
	for _, status := range []int{
		http.StatusBadGateway,
		http.StatusServiceUnavailable,
		http.StatusGatewayTimeout,
	} {
		e := refusal.New(
			"post report",
			upstream_server.Answered(t, status),
			[]byte(`{"error":"roster unreachable"}`),
		)
		assert.True(t, relayed.Is(e))
		assert.True(t, unavailable.Is(e))
		assert.String(t, "post report: roster unreachable", e.Error())
	}
}

func TestRefusalKeepsThrottlingUnrelayed(t *testing.T) {
	e := refusal.New(
		"post report",
		upstream_server.Answered(t, http.StatusTooManyRequests),
		nil,
	)
	assert.True(t, unavailable.Is(e))
	assert.False(t, relayed.Is(e))
}

func TestUpstreamTableLeavesGatewayUnrelayed(t *testing.T) {
	e := refusal.NewTable().Classify(
		http.StatusServiceUnavailable,
		"seal status: 503 Service Unavailable",
	)
	assert.True(t, unavailable.Is(e))
	assert.False(t, relayed.Is(e))
}
