package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/usage_window"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/usage_tester"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/web/usage_page"
	"strings"
	"testing"
	"time"
)

func TestUsageWindowNowRunsOnServiceClock(t *testing.T) {
	s := service_tester.New(t)
	s.Store.Advance(usage_tester.Now().Sub(s.Store.Clock()()))
	assert.NoError(
		t,
		s.Usage.RecordRateLimits(
			t.Context(),
			0,
			20,
			time.Time{},
			usage_tester.Now().Add(24*time.Hour),
		),
	)
	w := s.Usage.UsageWindow(t.Context())
	assert.FatalNotNil(t, w)
	assert.String(t, "2026-11-09T12:00:00Z", w.Now.UTC().Format(time.RFC3339))
}

func TestUsageChartWithoutNowDrawsNoNowMarker(t *testing.T) {
	w := usage_window.New(
		usage_tester.Now().Add(-7*24*time.Hour),
		usage_tester.Now(),
		time.Time{},
		nil,
		nil,
	)
	var markup strings.Builder
	assert.NoError(t, usage_page.Chart(w).Render(&markup))
	assert.StringNotContains(t, "chart-now", markup.String())
}
