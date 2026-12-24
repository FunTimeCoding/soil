package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/unit/worker_tester"
	"testing"
)

func TestCancelledCallerKeepsThreadSubscription(t *testing.T) {
	_, k := worker_tester.New(t).SinkConnector()
	o := service_tester.New(t, service_tester.WithConnector(k))
	o.Mattermost.AddPost("alfa")
	s := o.Service()
	o.Subscribe("alfa", "kilo", "")
	x, cancel := context.WithCancel(t.Context())
	cancel()
	_, e := s.Unsubscribe(x, "kilo", "alfa")
	assert.ErrorIs(t, e, context.Canceled)
	assert.True(t, s.Watching("alfa"))
	removed, f := s.Unsubscribe(t.Context(), "kilo", "alfa")
	assert.NoError(t, f)
	assert.True(t, removed)
}
