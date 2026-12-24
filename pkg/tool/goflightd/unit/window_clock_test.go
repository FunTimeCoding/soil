package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/time/clock_tester"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/model/event"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/store"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/unit/base"
	"testing"
	"time"
)

func TestEventWindowRunsOnServiceClock(t *testing.T) {
	s := base.New(t, base.WithClock(clock_tester.Window))
	assert.NoError(
		t,
		store.New(s.Mapper()).CreateEvent(
			t.Context(),
			*event.New(
				clock_tester.Window().Add(-30*time.Minute),
				"airportd",
				"com.apple.wifi",
				"scan",
				"clocked",
			),
		),
	)
	r, e := s.GeneratedClient().GetEventsWithResponse(
		t.Context(),
		&client.GetEventsParams{},
	)
	assert.NoError(t, e)
	assert.Count(t, 1, *r.JSON200)
	assert.String(t, "clocked", (*r.JSON200)[0].Message)
}
