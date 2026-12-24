package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	errorsConstant "github.com/funtimecoding/soil/pkg/errors/constant"
	"github.com/funtimecoding/soil/pkg/peer/constant"
	"github.com/funtimecoding/soil/pkg/peer/outage_tracker/outage_edge"
	"testing"
	"time"
)

func TestEdgeStringAndContext(t *testing.T) {
	start := outage_edge.Start("sentry", errorsConstant.Refused)
	assert.String(t, "sentry down: connection refused", start.String())
	c := start.Context()
	assert.String(t, "unreachable", c[constant.StateKey].(string))
	assert.String(t, "connection refused", c[constant.ReasonKey].(string))
	end := outage_edge.End("sentry", 2*time.Minute)
	assert.String(t, "sentry up after 2m0s", end.String())
	c = end.Context()
	assert.String(t, "reachable", c[constant.StateKey].(string))
	assert.String(t, "2m0s", c[constant.DurationKey].(string))
}
