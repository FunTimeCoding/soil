package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/overview"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/web/alert_page"
	"github.com/funtimecoding/soil/pkg/web/markup_tester"
	"github.com/funtimecoding/soil/pkg/web/web_tester"
	"github.com/prometheus/alertmanager/api/v2/models"
	"testing"
	"time"
)

func TestRootServesAlertOverviewBesideMetrics(t *testing.T) {
	page := base.New(t).Served().Body(t, "/")
	assert.StringContains(t, "Waiting for the first read", page)
	markup_tester.New(t).AssertAttribute(
		"/metrics",
		page,
		"nav a[href='/metrics']",
		"href",
	)
}

func TestActiveCardLeadsToItsDetail(t *testing.T) {
	o := overview.New()
	o.Read = true
	a := alert.NewBasic(
		"lima",
		"Whiskey",
		prometheusConstant.CriticalSeverity,
		"November",
	)
	a.Link = "https://alertmanager.example/#/alerts?fingerprint=lima"
	a.Labels = models.LabelSet{"instance": "oscar", "namespace": "papa"}
	o.Alerts = []*alert.Alert{a}
	body := web_tester.New(t).Render(alert_page.Active(o, time.Now()))
	m := markup_tester.New(t)
	m.AssertAttribute("/alert/lima", body, "article a[href]", "href")
	assert.StringContains(t, "oscar · papa", body)
	assert.StringContains(t, "November", body)
	assert.StringContains(t, "critical", body)
	assert.StringContains(t, "var(--bad)", body)
	m.AssertCount(1, body, "article#alert-lima")
}

func TestCardSubtitleNamesRepeatedValueOnce(t *testing.T) {
	o := overview.New()
	o.Read = true
	a := alert.NewBasic(
		"quebec",
		"Romeo",
		prometheusConstant.WarningSeverity,
		"",
	)
	a.Labels = models.LabelSet{"job": "sierra", "service": "sierra"}
	o.Alerts = []*alert.Alert{a}
	body := web_tester.New(t).Render(alert_page.Active(o, time.Now()))
	assert.StringContains(t, `<p class="card-subtitle">sierra</p>`, body)
}

func TestSuppressedAlertFoldedNotActive(t *testing.T) {
	o := overview.New()
	o.Read = true
	a := alert.NewBasic(
		"quebec",
		"Romeo",
		prometheusConstant.WarningSeverity,
		"",
	)
	a.State = "suppressed"
	a.Raw = &models.GettableAlert{
		Status: &models.AlertStatus{SilencedBy: []string{"sierra"}},
	}
	o.Alerts = []*alert.Alert{a}
	active := web_tester.New(t).Render(alert_page.Active(o, time.Now()))
	folded := web_tester.New(t).Render(alert_page.Folded(o, time.Now()))
	assert.StringNotContains(t, "Romeo", active)
	assert.StringContains(t, "Nothing firing", active)
	assert.StringContains(t, "1 silenced or inhibited", folded)
	assert.StringContains(t, "silenced", folded)
	assert.StringContains(t, "Romeo", folded)
}

func TestUnreachableAlertmanagerNotNothingFiring(t *testing.T) {
	o := overview.New()
	o.Read = true
	o.UnreachableInstances = []string{"tango"}
	body := web_tester.New(t).Render(alert_page.Active(o, time.Now()))
	assert.StringContains(t, "tango is unreachable", body)
	assert.StringNotContains(t, "Nothing firing", body)
}

func TestSummaryCountsBySeverityAndSuppression(t *testing.T) {
	o := overview.New()
	o.Read = true
	quiet := alert.NewBasic(
		"uniform",
		"Victor",
		prometheusConstant.WarningSeverity,
		"",
	)
	quiet.State = "suppressed"
	o.Alerts = []*alert.Alert{
		alert.NewBasic(
			"whiskey",
			"Xray",
			prometheusConstant.CriticalSeverity,
			"",
		),
		alert.NewBasic(
			"yankee",
			"Zulu",
			prometheusConstant.CriticalSeverity,
			"",
		),
		quiet,
	}
	o.UnreachableInstances = []string{"alfa"}
	assert.Strings(
		t,
		[]string{"2 critical", "1 silenced or inhibited", "alfa unreachable"},
		alert_page.Summary(o),
	)
}

func TestCardSubtitleFallsBackToAlertsOwnLabels(t *testing.T) {
	o := overview.New()
	o.Read = true
	a := alert.NewBasic(
		"tango",
		"Uniform",
		prometheusConstant.WarningSeverity,
		"",
	)
	a.Labels = models.LabelSet{
		prometheusConstant.AlertnameLabel:  "Uniform",
		prometheusConstant.SeverityLabel:   "warning",
		prometheusConstant.PrometheusLabel: "victor",
		"ref":                              "whiskey",
		"project":                          "xray",
		"source":                           "yankee",
	}
	o.Alerts = []*alert.Alert{a}
	body := web_tester.New(t).Render(alert_page.Active(o, time.Now()))
	assert.StringContains(
		t,
		`<p class="card-subtitle">xray · whiskey · yankee</p>`,
		body,
	)
}

func TestCardSubtitlePrefersIdentifyingLabels(t *testing.T) {
	o := overview.New()
	o.Read = true
	a := alert.NewBasic("zulu", "Alfa", prometheusConstant.WarningSeverity, "")
	a.Labels = models.LabelSet{"instance": "bravo", "project": "charlie"}
	o.Alerts = []*alert.Alert{a}
	body := web_tester.New(t).Render(alert_page.Active(o, time.Now()))
	assert.StringContains(t, `<p class="card-subtitle">bravo</p>`, body)
}
