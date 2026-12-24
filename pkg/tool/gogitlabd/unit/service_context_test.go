package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/unit/service_tester"
	"testing"
)

func TestCancelledCallerKeepsSubscription(t *testing.T) {
	o := service_tester.New(t, service_tester.WithWatches())
	o.SeedWatched()
	o.Subscribe("kilo")
	x, cancel := context.WithCancel(t.Context())
	cancel()
	_, e := o.Service().UnsubscribeMergeRequest(
		x,
		constant.FixtureInstance,
		constant.FixtureProject,
		constant.FixtureRequest,
		"kilo",
	)
	assert.ErrorIs(t, e, context.Canceled)
	removed, f := o.Service().UnsubscribeMergeRequest(
		t.Context(),
		constant.FixtureInstance,
		constant.FixtureProject,
		constant.FixtureRequest,
		"kilo",
	)
	assert.NoError(t, f)
	assert.True(t, removed)
}
