package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/model/usage_event"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/types/query_option"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/types/summary_option"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/unit/base"
	"testing"
	"time"
)

func TestStoreWindowsKeepStartAndExcludeEnd(t *testing.T) {
	at := time.Date(2026, 10, 25, 0, 30, 0, 0, time.UTC)
	s := base.New(t).Store()
	assert.NoError(
		t,
		s.Create(
			t.Context(),
			&usage_event.Event{
				Tool:       "alfa",
				Surface:    constant.SurfaceWebService,
				Actor:      "bravo",
				Outcome:    constant.OutcomeSuccess,
				Kind:       "call",
				CreateTime: at,
			},
		),
	)
	start := at.Format(time.RFC3339)
	earlier := at.Add(-time.Hour).Format(time.RFC3339)
	later := at.Add(time.Hour).Format(time.RFC3339)
	recentEnding := query_option.New()
	recentEnding.Start = earlier
	recentEnding.End = start
	endingRecent, e := s.Recent(t.Context(), recentEnding)
	assert.NoError(t, e)
	assert.Count(t, 0, endingRecent)
	recentStarting := query_option.New()
	recentStarting.Start = start
	recentStarting.End = later
	startingRecent, f := s.Recent(t.Context(), recentStarting)
	assert.NoError(t, f)
	assert.Count(t, 1, startingRecent)
	summaryEnding := summary_option.New()
	summaryEnding.Start = earlier
	summaryEnding.End = start
	endingSummary, g := s.Summary(t.Context(), summaryEnding)
	assert.NoError(t, g)
	assert.Count(t, 0, endingSummary)
	summaryStarting := summary_option.New()
	summaryStarting.Start = start
	summaryStarting.End = later
	startingSummary, h := s.Summary(t.Context(), summaryStarting)
	assert.NoError(t, h)
	assert.Count(t, 1, startingSummary)
}
