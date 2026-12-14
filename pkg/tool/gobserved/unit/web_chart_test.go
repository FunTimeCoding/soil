package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/alert_chart"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/alert_tester"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/web/alert_page"
	"github.com/funtimecoding/soil/pkg/web/markup_tester"
	"github.com/funtimecoding/soil/pkg/web/web_tester"
	"strings"
	"testing"
)

func TestChartsOnePerComparison(t *testing.T) {
	body := web_tester.New(t).Render(
		alert_page.Charts(
			[]*alert_chart.Chart{
				alert_tester.Charted("hotel > 1", 3),
				alert_tester.Charted("juliett < 2", 1),
			},
		),
	)
	m := markup_tester.New(t)
	m.AssertCount(2, body, "svg")
	assert.StringContains(t, "hotel &gt; 1", body)
	assert.StringContains(t, "juliett &lt; 2", body)
}

func TestChartsConstantThresholdDashed(t *testing.T) {
	body := web_tester.New(t).Render(
		alert_page.Charts(
			[]*alert_chart.Chart{alert_tester.Charted("hotel > 1", 3)},
		),
	)
	markup_tester.New(t).AssertCount(1, body, "path.chart-threshold")
}

func TestChartsLabelValuesCompact(t *testing.T) {
	body := web_tester.New(t).Render(
		alert_page.Charts(
			[]*alert_chart.Chart{alert_tester.Charted("hotel > 93600", 100000)},
		),
	)
	assert.StringContains(t, ">150.0k<", body)
}

func TestChartsMissingSeriesSentence(t *testing.T) {
	body := web_tester.New(t).Render(alert_page.Charts(nil))
	assert.StringContains(t, "Fires on a missing series", body)
}

func TestChartWindowEmptySentence(t *testing.T) {
	c := alert_tester.Charted("hotel > 1", 3)
	c.Left = nil
	body := web_tester.New(t).Render(alert_page.Charts([]*alert_chart.Chart{c}))
	assert.StringContains(t, "No data for this alert", body)
	markup_tester.New(t).AssertCount(0, body, "svg")
}

func TestChartRegionLoadsChartRoute(t *testing.T) {
	body := web_tester.New(t).Render(alert_page.ChartRegion("alfa"))
	markup_tester.New(t).AssertAttribute(
		"/alert/alfa/chart",
		body,
		"div[hx-get]",
		"hx-get",
	)
}

func TestChartRouteUnknownAlertEmpty(t *testing.T) {
	body := base.New(t).Served().Body(t, "/alert/missing/chart")
	assert.False(t, strings.Contains(body, "<svg"))
	assert.False(t, strings.Contains(body, "Prometheus did not answer"))
}
