package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/silence"
	"github.com/funtimecoding/soil/pkg/prometheus/rule"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/overview"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/alert_tester"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/web/alert_page"
	"github.com/funtimecoding/soil/pkg/web/markup_tester"
	"github.com/funtimecoding/soil/pkg/web/web_tester"
	"github.com/prometheus/alertmanager/api/v2/models"
	"github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/prometheus/common/model"
	"testing"
	"time"
)

func TestDetailShowsAlertRuleAndLinks(t *testing.T) {
	o := overview.New()
	o.Read = true
	a := alert_tester.FiringAlert(
		"alfa",
		"Bravo",
		map[string]string{"instance": "charlie"},
	)
	a.Raw.Annotations = models.LabelSet{"description": "delta"}
	a.Raw.Labels["region"] = "lima"
	a.Link = "https://alertmanager.example/#/alerts?echo"
	a.Runbook = "https://runbook.example/foxtrot"
	o.Alerts = append(o.Alerts, a)
	o.AlertOrigin["alfa"] = "golf"
	o.Rules["golf"] = []*rule.Rule{
		rule.NewAlert(
			&v1.AlertingRule{
				Name:     "Bravo",
				Query:    "hotel > 1",
				Duration: 600,
				Health:   "ok",
				Alerts: []*v1.Alert{
					{
						Labels: model.LabelSet{
							"alertname": "Bravo",
							"instance":  "kilo",
						},
						Value: "9",
					},
					{
						Labels: model.LabelSet{
							"alertname": "Bravo",
							"instance":  "charlie",
						},
						Value: "3",
					},
				},
			},
			&v1.RuleGroup{Name: "india"},
		),
	}
	body := web_tester.New(t).Render(
		alert_page.Detail(
			o,
			"alfa",
			"https://graph.example/juliett",
			time.Now(),
		),
	)
	m := markup_tester.New(t)
	assert.StringContains(t, "charlie", body)
	assert.StringContains(t, "delta", body)
	assert.StringContains(t, "india", body)
	assert.StringContains(t, "hotel &gt; 1", body)
	assert.StringContains(t, "10m0s", body)
	m.AssertCount(
		1,
		body,
		"a[href='https://alertmanager.example/#/alerts?echo']",
	)
	m.AssertCount(1, body, "a[href='https://graph.example/juliett']")
	m.AssertCount(1, body, "a[href='https://runbook.example/foxtrot']")
	m.AssertCount(3, body, "form[action='/alert/alfa/silence']")
	assert.StringContains(t, ">3<", body)
	assert.StringNotContains(t, ">9<", body)
}

func TestDetailListsSiblingsAndItsSilences(t *testing.T) {
	o := overview.New()
	o.Read = true
	silenced := alert_tester.FiringAlert(
		"kilo",
		"Lima",
		map[string]string{"instance": "mike"},
	)
	silenced.State = "suppressed"
	silenced.Raw.Status = &models.AlertStatus{SilencedBy: []string{"whiskey"}}
	o.Alerts = append(
		o.Alerts,
		silenced,
		alert_tester.FiringAlert(
			"oscar",
			"Lima",
			map[string]string{"instance": "papa"},
		),
	)
	o.Silences = []*silence.Silence{
		alert_tester.ActiveSilence("whiskey", "Lima"),
		alert_tester.ActiveSilence("quebec", "Romeo"),
	}
	body := web_tester.New(t).Render(
		alert_page.Detail(o, "kilo", "", time.Now()),
	)
	m := markup_tester.New(t)
	assert.StringContains(t, "1 more from this rule", body)
	m.AssertCount(1, body, "a[href='/alert/oscar']")
	assert.StringContains(t, "1 silences", body)
	m.AssertCount(1, body, "form[action='/silence/whiskey/expire']")
	m.AssertCount(0, body, "form[action='/silence/quebec/expire']")
	m.AssertCount(0, body, "form[action='/alert/kilo/silence']")
	assert.StringContains(t, "not found among the rules read", body)
}

func TestDetailOfGoneAlertSaysNoLongerFiring(t *testing.T) {
	o := overview.New()
	o.Read = true
	body := web_tester.New(t).Render(
		alert_page.Detail(o, "sierra", "", time.Now()),
	)
	assert.StringContains(t, "No longer firing.", body)
	markup_tester.New(t).AssertCount(1, body, "a[href='/']")
}

func TestDetailServedLiveForItsFingerprint(t *testing.T) {
	s := base.New(t, base.WithSkipGrafana(), base.WithAlert())
	s.Alert.Alfa().Alertmanager.Add(
		alert_tester.FiringAlert(
			"tango",
			"Uniform",
			map[string]string{"instance": "victor"},
		),
	)
	body := s.Read().Body(t, "/alert/tango")
	assert.StringContains(t, "Uniform</title>", body)
	assert.StringContains(t, "victor", body)
	assert.StringContains(t, "fingerprint=tango", body)
	assert.StringContains(t, "alert-detail", body)
}
