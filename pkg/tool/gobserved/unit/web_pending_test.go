package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/overview"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/pending"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/web/alert_page"
	"github.com/funtimecoding/soil/pkg/web/markup_tester"
	"github.com/funtimecoding/soil/pkg/web/web_tester"
	"testing"
	"time"
)

func TestPendingListsRuleTargetAndFiringTime(t *testing.T) {
	o := overview.New()
	o.Read = true
	fires := time.Date(2026, 1, 1, 10, 42, 0, 0, time.UTC)
	o.Pending = []*pending.Pending{
		{
			Rule:   "Tango",
			Labels: map[string]string{"instance": "uniform", "pod": "victor"},
			Fires:  fires,
		},
	}
	body := web_tester.New(t).Render(alert_page.Pending(o))
	m := markup_tester.New(t)
	m.AssertCount(1, body, "details[open] table tr")
	assert.StringContains(t, "1 pending", body)
	assert.StringContains(t, "Tango", body)
	assert.StringContains(t, "uniform · victor", body)
	assert.StringContains(t, "fires ~2026-01-01", body)
}

func TestPendingEmptyRendersNothing(t *testing.T) {
	o := overview.New()
	o.Read = true
	body := web_tester.New(t).Render(alert_page.Pending(o))
	assert.StringNotContains(t, "pending", body)
}

func TestUnreachablePrometheusNotNothingPending(t *testing.T) {
	o := overview.New()
	o.Read = true
	o.UnreachableRuleInstances = []string{"whiskey"}
	body := web_tester.New(t).Render(alert_page.Pending(o))
	assert.StringContains(t, "Prometheus of whiskey is unreachable.", body)
}

func TestSummaryCountsPendingAndUnreachablePrometheus(t *testing.T) {
	o := overview.New()
	o.Read = true
	o.Pending = []*pending.Pending{{Rule: "Xray"}, {Rule: "Yankee"}}
	o.UnreachableRuleInstances = []string{"zulu"}
	assert.Strings(
		t,
		[]string{"nothing firing", "2 pending", "zulu Prometheus unreachable"},
		alert_page.Summary(o),
	)
}

func TestPendingRowFallsBackToRulesOwnLabels(t *testing.T) {
	o := overview.New()
	o.Read = true
	o.Pending = []*pending.Pending{
		{
			Rule: "Delta",
			Labels: map[string]string{
				"alertname": "Delta",
				"severity":  "warning",
				"project":   "echo",
			},
		},
	}
	body := web_tester.New(t).Render(alert_page.Pending(o))
	assert.StringContains(t, "<td>echo</td>", body)
	assert.StringNotContains(t, "warning", body)
}
