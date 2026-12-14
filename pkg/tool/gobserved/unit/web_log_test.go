package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/alert_log"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/alert_tester"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/web/alert_page"
	"github.com/funtimecoding/soil/pkg/web/markup_tester"
	"github.com/funtimecoding/soil/pkg/web/web_tester"
	"strings"
	"testing"
)

func TestLogsUnnamedSentence(t *testing.T) {
	body := web_tester.New(t).Render(alert_page.Logs(alert_log.New()))
	assert.StringContains(t, "names no pod or Kubernetes object", body)
}

func TestLogsEventsThenLines(t *testing.T) {
	l := alert_log.New()
	l.Named = true
	l.Pod = true
	e := alert_log.NewEvent(
		alert_tester.ChartNow(),
		"FailedScheduling",
		"Warning",
		"mike",
	)
	e.Count = 3
	l.Events = []*alert_log.Event{e}
	l.Lines = []*alert_log.Line{
		alert_log.NewLine(alert_tester.ChartNow(), "ERROR", "oscar"),
	}
	body := web_tester.New(t).Render(alert_page.Logs(l))
	m := markup_tester.New(t)
	m.AssertCount(2, body, "section")
	m.AssertCount(2, body, "tr")
	assert.StringContains(t, "FailedScheduling", body)
	assert.StringContains(t, "×3", body)
	assert.StringContains(t, "var(--bad)", body)
	assert.StringContains(t, "var(--warn)", body)
}

func TestLogsEmptySectionsSay(t *testing.T) {
	l := alert_log.New()
	l.Named = true
	l.Pod = true
	body := web_tester.New(t).Render(alert_page.Logs(l))
	assert.StringContains(t, "No events in the window.", body)
	assert.StringContains(t, "No log lines in the window.", body)
}

func TestLogsEventsOnlyForObject(t *testing.T) {
	l := alert_log.New()
	l.Named = true
	body := web_tester.New(t).Render(alert_page.Logs(l))
	markup_tester.New(t).AssertCount(1, body, "section")
}

func TestLogRegionLoadsLogRoute(t *testing.T) {
	body := web_tester.New(t).Render(alert_page.LogRegion("alfa"))
	markup_tester.New(t).AssertAttribute(
		"/alert/alfa/log",
		body,
		"div[hx-get]",
		"hx-get",
	)
}

func TestLogRouteUnknownAlertEmpty(t *testing.T) {
	body := base.New(t).Served().Body(t, "/alert/missing/log")
	assert.False(t, strings.Contains(body, "<section"))
	assert.False(t, strings.Contains(body, "Loki did not answer"))
}
