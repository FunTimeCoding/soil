package unit

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/web/component/chart"
	"github.com/funtimecoding/soil/pkg/web/component/chart/series"
	"github.com/funtimecoding/soil/pkg/web/web_tester"
	"strings"
	"testing"
	"time"
)

func TestChartRangeLabelsThroughFormat(t *testing.T) {
	start := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	markup := web_tester.New(t).Render(
		chart.New(start, start.Add(6*time.Hour)).
			WithRange(200, 600).
			WithFormat(
				func(v float64) string { return fmt.Sprintf("%.0f B", v) },
			).
			Node(),
	)
	assert.StringContains(t, ">200 B<", markup)
	assert.StringContains(t, ">400 B<", markup)
	assert.StringContains(t, ">600 B<", markup)
	assert.False(t, strings.Contains(markup, "%<"))
}

func TestChartRangeMinimumAtBottom(t *testing.T) {
	start := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	low := series.New("Low", "chart-series-a").
		Add(start, 200).
		Add(start.Add(time.Hour), 600)
	markup := web_tester.New(t).Render(
		chart.New(start, start.Add(6*time.Hour)).
			WithRange(200, 600).
			WithSeries(low).
			Node(),
	)
	assert.StringContains(t, `d="M 44.0 234.0 H 147.3 V 14.0`, markup)
}

func TestChartShortWindowTicksHours(t *testing.T) {
	start := time.Date(2026, 12, 14, 10, 30, 0, 0, time.UTC)
	markup := web_tester.New(t).Render(
		chart.New(start, start.Add(6*time.Hour)).Node(),
	)
	assert.StringContains(t, ">11:00<", markup)
	assert.StringContains(t, ">16:00<", markup)
	assert.False(t, strings.Contains(markup, ">Mon<"))
}

func TestChartHourTicksStayFew(t *testing.T) {
	start := time.Date(2026, 12, 14, 0, 30, 0, 0, time.UTC)
	markup := web_tester.New(t).Render(
		chart.New(start, start.Add(40*time.Hour)).Node(),
	)
	assert.StringContains(t, ">06:00<", markup)
	assert.False(t, strings.Contains(markup, ">07:00<"))
	assert.False(t, strings.Contains(markup, ">05:00<"))
}

func TestChartLongWindowTicksDays(t *testing.T) {
	start := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	markup := web_tester.New(t).Render(
		chart.New(start, start.AddDate(0, 0, 7)).Node(),
	)
	assert.StringContains(t, ">Tue<", markup)
	assert.False(t, strings.Contains(markup, ">11:00<"))
}

func TestChartRangeWidensToWholeSteps(t *testing.T) {
	start := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	markup := web_tester.New(t).Render(
		chart.New(start, start.Add(6*time.Hour)).
			WithRange(0, 82).
			WithFormat(func(v float64) string { return fmt.Sprintf("%.0f", v) }).
			Node(),
	)
	assert.StringContains(t, ">25<", markup)
	assert.StringContains(t, ">100<", markup)
	assert.False(t, strings.Contains(markup, ">82<"))
	assert.False(t, strings.Contains(markup, ">41<"))
}

func TestChartSmallRangeLabelsWholeCounts(t *testing.T) {
	start := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	markup := web_tester.New(t).Render(
		chart.New(start, start.Add(3*time.Hour)).
			WithRange(0, 5).
			WithFormat(func(v float64) string { return fmt.Sprintf("%.0f", v) }).
			Node(),
	)
	assert.StringContains(t, ">2<", markup)
	assert.StringContains(t, ">4<", markup)
	assert.StringContains(t, ">6<", markup)
	assert.False(t, strings.Contains(markup, ">1<"))
	assert.False(t, strings.Contains(markup, ">5<"))
}
