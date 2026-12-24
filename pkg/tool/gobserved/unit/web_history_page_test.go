package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/alert_tester"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/web/history_page"
	"github.com/funtimecoding/soil/pkg/web/markup_tester"
	"strings"
	"testing"
	"time"
)

func TestHistoryPageOffersWindowsDayCurrent(t *testing.T) {
	body := base.New(t, base.WithSkipGrafana()).Served().Body(
		t,
		constant.HistoryPath,
	)
	m := markup_tester.New(t)
	m.AssertCount(3, body, ".cluster a")
	m.AssertAttribute(
		"/history?window=day",
		body,
		`.cluster a[aria-current]`,
		"href",
	)
	m.AssertAttribute(
		"/history/region?window=day",
		body,
		"div[hx-get]",
		"hx-get",
	)
}

func TestHistoryPageUnknownWindowFallsToDay(t *testing.T) {
	body := base.New(t, base.WithSkipGrafana()).Served().Body(
		t,
		"/history?window=decade",
	)
	markup_tester.New(t).AssertAttribute(
		"/history/region?window=day",
		body,
		"div[hx-get]",
		"hx-get",
	)
}

func TestHistoryPageOfRuleLeadsBack(t *testing.T) {
	body := base.New(t, base.WithSkipGrafana()).Served().Body(
		t,
		"/history?name=Charlie",
	)
	m := markup_tester.New(t)
	m.AssertAttribute(
		"/history/region?name=Charlie",
		body,
		"div[hx-get]",
		"hx-get",
	)
	assert.StringContains(t, "All alerts", body)
}

func TestHistoryRegionShowsRulesAndRecords(t *testing.T) {
	s := base.New(
		t,
		base.WithSkipGrafana(),
		base.WithAlert(alert_tester.WithInstances("alfa")),
	)
	s.Alert.Alfa().Alertmanager.Add(
		alert_tester.FiringAlert("bravo", "Charlie", nil),
	)
	s.ReadAlertmanagers()
	body := s.Served().Body(t, "/history/region?window=week")
	m := markup_tester.New(t)
	m.AssertCount(2, body, "section")
	m.AssertCount(2, body, `a[href="/history?name=Charlie"]`)
	assert.StringContains(t, ">alfa<", body)
	assert.StringContains(t, ">firing<", body)
}

func TestHistoryRegionQuietWindowSays(t *testing.T) {
	s := base.New(
		t,
		base.WithSkipGrafana(),
		base.WithAlert(alert_tester.WithInstances("alfa")),
	)
	body := s.Served().Body(t, "/history/region?window=day")
	assert.StringContains(t, "Nothing fired in the window.", body)
}

func TestHistoryRegionRuleDrawsStrip(t *testing.T) {
	s := base.New(
		t,
		base.WithSkipGrafana(),
		base.WithAlert(alert_tester.WithInstances("alfa")),
	)
	s.Alert.Alfa().Alertmanager.Add(
		alert_tester.FiringAlert("bravo", "Charlie", nil),
	)
	s.Alert.Alfa().Alertmanager.Add(
		alert_tester.FiringAlert("delta", "Echo", nil),
	)
	s.ReadAlertmanagers()
	body := s.Served().Body(t, "/history/region?name=Charlie")
	m := markup_tester.New(t)
	m.AssertCount(1, body, "rect.strip-span-accent")
	assert.False(t, strings.Contains(body, ">Echo<"))
}

func TestBannerLeadsToHistory(t *testing.T) {
	body := base.New(t, base.WithSkipGrafana()).Served().Body(
		t,
		constant.MetricsPath,
	)
	markup_tester.New(t).AssertCount(1, body, `nav a[href="/history"]`)
}

func TestHistoryWindowsSpanDayWeekMonth(t *testing.T) {
	assert.Duration(t, 24*time.Hour, history_page.Span(constant.DayWindow))
	assert.Duration(t, 7*24*time.Hour, history_page.Span(constant.WeekWindow))
	assert.Duration(t, 30*24*time.Hour, history_page.Span(constant.MonthWindow))
	assert.Duration(t, 24*time.Hour, history_page.Span("decade"))
}

func TestHistoryRegionResolvedRecordNotFiring(t *testing.T) {
	s := base.New(
		t,
		base.WithSkipGrafana(),
		base.WithAlert(alert_tester.WithInstances("alfa")),
	)
	s.Alert.Alfa().Alertmanager.Add(
		alert_tester.FiringAlert("bravo", "Charlie", nil),
	)
	s.ReadAlertmanagers()
	s.Alert.Alfa().Alertmanager.Remove("bravo")
	s.ReadAlertmanagers()
	body := s.Served().Body(t, "/history/region?window=day")
	assert.StringContains(t, ">Charlie<", body)
	assert.False(t, strings.Contains(body, ">firing<"))
}
