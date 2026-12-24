package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/time/clock_tester"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/model/usage_event"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/unit/base"
	"testing"
	"time"
)

func TestHeatmapWindowRunsOnServiceClock(t *testing.T) {
	b := base.New(t, base.WithClock(clock_tester.Window))
	assert.NoError(
		t,
		b.Store().Create(
			t.Context(),
			&usage_event.Event{
				Tool:       "clocked_tool",
				Surface:    constant.SurfaceWebService,
				Actor:      "tester",
				Outcome:    constant.OutcomeSuccess,
				Kind:       "call",
				CreateTime: clock_tester.Window().Add(-time.Hour),
			},
		),
	)
	s := b.Served()
	heatmap, e := s.Requester(t).Bytes(
		t.Context(),
		s.Target(constant.HeatmapPath),
	)
	assert.NoError(t, e)
	assert.StringContains(t, "clocked_tool", string(heatmap))
}
