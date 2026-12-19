package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"
	"github.com/funtimecoding/soil/pkg/prometheus/rule"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/convert/alert_convert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/convert/metric_convert"
	"github.com/prometheus/client_golang/api/prometheus/v1"
	"testing"
)

func TestConvertedAlertLeavesEmptyOptionalsOut(t *testing.T) {
	v := alert_convert.Alert(alert.NewBasic("lima", "Sierra", "", ""))
	assert.String(t, "Sierra", v.Name)
	assert.Nil(t, v.Link)
	assert.Nil(t, v.Labels)
	assert.Nil(t, v.Runbook)
}

func TestConvertedAlertCarriesLinkAndLabels(t *testing.T) {
	a := alert.NewBasic("lima", "Sierra", "", "")
	a.Link = "https://november.example"
	a.Remaining = map[string]string{"oscar": "papa"}
	v := alert_convert.Alert(a)
	assert.FatalNotNil(t, v.Link)
	assert.String(t, "https://november.example", *v.Link)
	assert.FatalNotNil(t, v.Labels)
	assert.String(t, "papa", (*v.Labels)["oscar"])
}

func TestConvertedRuleWithoutAlertsLeavesThemOut(t *testing.T) {
	v := metric_convert.Rule(
		rule.NewAlert(
			&v1.AlertingRule{Name: "Quebec"},
			&v1.RuleGroup{Name: "romeo"},
		),
	)
	assert.String(t, "alert", v.Type)
	assert.Nil(t, v.Alerts)
	assert.Nil(t, v.Duration)
}

func TestConvertedAlertCarriesRunbook(t *testing.T) {
	a := alert.NewBasic("lima", "Sierra", "", "")
	a.Runbook = "https://romeo.example"
	v := alert_convert.Alert(a)
	assert.FatalNotNil(t, v.Runbook)
	assert.String(t, "https://romeo.example", *v.Runbook)
}

func TestConvertedRuleCarriesItsFor(t *testing.T) {
	r := rule.NewAlert(
		&v1.AlertingRule{Name: "Romeo", Duration: 300},
		&v1.RuleGroup{Name: "sierra"},
	)
	assert.Integer(t, 300, *metric_convert.Rule(r).Duration)
}
