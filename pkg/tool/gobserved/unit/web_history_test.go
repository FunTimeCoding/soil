package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/alert_history"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/alert_tester"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/web/alert_page"
	"github.com/funtimecoding/soil/pkg/web/markup_tester"
	"github.com/funtimecoding/soil/pkg/web/web_tester"
	"strings"
	"testing"
	"time"
)

func TestHistoryQuietSentence(t *testing.T) {
	now := alert_tester.ChartNow()
	body := web_tester.New(t).Render(
		alert_page.History(
			alert_history.New(
				prometheusConstant.CriticalSeverity,
				now.AddDate(0, 0, -30),
				now,
			),
		),
	)
	assert.StringContains(t, "did not fire in the window", body)
	markup_tester.New(t).AssertText("History", body, "section > h4")
	assert.False(t, strings.Contains(body, "<svg"))
}

func TestHistoryOwnAccentedOthersQuiet(t *testing.T) {
	now := alert_tester.ChartNow()
	h := alert_history.New(
		prometheusConstant.CriticalSeverity,
		now.AddDate(0, 0, -30),
		now,
	)
	own := alert_history.NewEpisode(
		now.Add(-time.Hour),
		now,
		map[string]string{"instance": "hotel"},
	)
	own.Own = true
	own.Firing = true
	h.Episodes = []*alert_history.Episode{
		own,
		alert_history.NewEpisode(
			now.AddDate(0, 0, -2),
			now.AddDate(0, 0, -2).Add(95*time.Minute),
			map[string]string{"instance": "india"},
		),
	}
	body := web_tester.New(t).Render(alert_page.History(h))
	m := markup_tester.New(t)
	m.AssertCount(1, body, "rect.strip-span-accent")
	m.AssertAttribute("707.0", body, "rect.strip-span-accent", "x")
	m.AssertAttribute(
		"fill: var(--bad)",
		body,
		"rect.strip-span-accent",
		"style",
	)
	m.AssertCount(2, body, "tr")
	m.AssertText("History", body, "section > h4")
	assert.StringContains(t, "this alert", body)
	assert.StringContains(t, ">firing<", body)
	assert.StringContains(t, "1h35m", body)
	assert.StringContains(t, "india", body)
}

func TestHistoryListCappedStripWhole(t *testing.T) {
	now := alert_tester.ChartNow()
	h := alert_history.New(
		prometheusConstant.WarningSeverity,
		now.AddDate(0, 0, -30),
		now,
	)

	for i := range 12 {
		start := now.Add(-time.Duration(i+1) * time.Hour)
		h.Episodes = append(
			h.Episodes,
			alert_history.NewEpisode(
				start,
				start.Add(10*time.Minute),
				map[string]string{"instance": "juliett"},
			),
		)
	}

	body := web_tester.New(t).Render(alert_page.History(h))
	m := markup_tester.New(t)
	m.AssertCount(10, body, "tr")
	m.AssertCount(12, body, "rect.strip-span")
}

func TestHistoryRegionLoadsHistoryRoute(t *testing.T) {
	body := web_tester.New(t).Render(alert_page.HistoryRegion("alfa"))
	markup_tester.New(t).AssertAttribute(
		"/alert/alfa/history",
		body,
		"div[hx-get]",
		"hx-get",
	)
}

func TestHistoryRouteUnknownAlertEmpty(t *testing.T) {
	body := base.New(t).Served().Body(t, "/alert/missing/history")
	assert.False(t, strings.Contains(body, "<svg"))
	assert.False(t, strings.Contains(body, "Prometheus did not answer"))
}
