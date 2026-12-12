package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/alert_tester"
	"testing"
	"time"
)

func TestSilencesCountMatchingAlerts(t *testing.T) {
	s := alert_tester.New(
		t,
		alert_tester.WithClock(
			func() time.Time {
				return time.Date(2026, 1, 1, 0, 30, 0, 0, time.UTC)
			},
		),
	).Serving(
		prometheusConstant.FixtureNarrowedSilences,
		prometheusConstant.FixtureHotelAlerts,
	)
	v, e := s.Silences(t.Context(), "alfa", false, "")
	assert.FatalOnError(t, e)
	assert.Count(t, 1, v)
	assert.Integer(t, 1, v[0].Matching)
}

func TestSilencesOutsideTheirWindowMatchNothing(t *testing.T) {
	s := alert_tester.New(
		t,
		alert_tester.WithClock(
			func() time.Time {
				return time.Date(2026, 1, 1, 2, 0, 0, 0, time.UTC)
			},
		),
	).Serving(
		prometheusConstant.FixtureNarrowedSilences,
		prometheusConstant.FixtureHotelAlerts,
	)
	v, e := s.Silences(t.Context(), "alfa", false, "")
	assert.FatalOnError(t, e)
	assert.Integer(t, 0, v[0].Matching)
}
