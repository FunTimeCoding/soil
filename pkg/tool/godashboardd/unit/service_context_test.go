package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/unit/service_tester"
	"testing"
)

func TestCancelledCallerCountsNoClick(t *testing.T) {
	v := service_tester.New(t).Service()
	x, cancel := context.WithCancel(t.Context())
	cancel()
	e := v.Click(x, "Grafana")
	summaries, f := v.Summaries(t.Context())
	assert.NoError(t, f)
	assert.Count(t, 0, summaries)
	assert.ErrorIs(t, e, context.Canceled)
}
