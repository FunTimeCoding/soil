package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/unit/command_tester"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"testing"
)

func TestAlertPrintsAlertWithItsRule(t *testing.T) {
	o := command_tester.New(t)
	o.Observe.Alerts.Alerts = []client.Alert{
		{
			Name:        "Hotel",
			Severity:    "warning",
			Fingerprint: "juliett",
			Start:       "2026-01-01T00:00:00Z",
		},
	}
	o.Observe.Rules.Rules = []client.Rule{
		{Name: "Hotel", Group: "india", Type: "alert", Health: "ok"},
	}
	output, failure, code := o.Run(constant.AlertUsage)
	assert.Integer(t, 0, code)
	assert.String(t, "", failure)
	assert.StringContains(t, "Hotel", output)
	assert.StringContains(t, "Rule:", output)
	assert.StringContains(t, "india", output)
	assert.Integer(t, 1, o.Observe.Closed)
}

func TestAlertWithoutAlertsSaysNoneRelevant(t *testing.T) {
	o := command_tester.New(t)
	output, _, _ := o.Run(constant.AlertUsage)
	assert.StringContains(t, "No relevant", output)
}

func TestAlertDefaultsLeaveOutUnratedAndSuppressed(t *testing.T) {
	o := command_tester.New(t)
	o.Run(constant.AlertUsage)
	p := o.Observe.AlertsAsked[0]
	assert.FatalNotNil(t, p.Filter)
	assert.String(t, `severity!="none"`, *p.Filter)
	assert.FatalNotNil(t, p.Silenced)
	assert.False(t, *p.Silenced)
	assert.FatalNotNil(t, p.Inhibited)
	assert.False(t, *p.Inhibited)
}

func TestAlertCriticalAsksCriticalSeverity(t *testing.T) {
	o := command_tester.New(t)
	o.Run(constant.AlertUsage, "--critical")
	assert.String(t, `severity="critical"`, *o.Observe.AlertsAsked[0].Filter)
}

func TestAlertSuppressedAsksSilencedToo(t *testing.T) {
	o := command_tester.New(t)
	o.Run(constant.AlertUsage, "--suppressed")
	p := o.Observe.AlertsAsked[0]
	assert.Nil(t, p.Silenced)
	assert.Nil(t, p.Inhibited)
}

func TestAlertAllAsksEverything(t *testing.T) {
	o := command_tester.New(t)
	o.Run(constant.AlertUsage, "--all")
	p := o.Observe.AlertsAsked[0]
	assert.Nil(t, p.Filter)
	assert.Nil(t, p.Silenced)
}

func TestAlertInstanceReachesClient(t *testing.T) {
	o := command_tester.New(t)
	o.Run(constant.AlertUsage, "--instance", "kilo")
	assert.String(t, "kilo", *o.Observe.AlertsAsked[0].Instance)
	assert.String(t, "kilo", *o.Observe.RulesAsked[0].Instance)
}

func TestAlertNotationKeepsMonitorIdentifier(t *testing.T) {
	o := command_tester.New(t)
	o.Observe.Alerts.Alerts = []client.Alert{
		{Name: "Hotel", Severity: "critical", Fingerprint: "juliett"},
		{Name: "Lima", Severity: "info", Fingerprint: "mike"},
	}
	output, _, code := o.Run(constant.AlertUsage, "--notation")
	assert.Integer(t, 0, code)
	assert.StringContains(t, `"alert-juliett"`, output)
	assert.StringNotContains(t, "alert-mike", output)
	assert.Count(t, 0, o.Observe.RulesAsked)
}

func TestAlertRulesFiringAsksFiringRules(t *testing.T) {
	o := command_tester.New(t)
	o.Observe.Rules.Rules = []client.Rule{
		{Name: "November", Group: "oscar", Type: "alert", Health: "ok"},
	}
	output, _, _ := o.Run(constant.AlertUsage, "--rules", "--firing")
	assert.StringContains(t, "November", output)
	assert.FatalNotNil(t, o.Observe.RulesAsked[0].State)
	assert.String(t, "firing", *o.Observe.RulesAsked[0].State)
	assert.Count(t, 0, o.Observe.AlertsAsked)
}

func TestAlertRulesPrintTheirFor(t *testing.T) {
	o := command_tester.New(t)
	o.Observe.Rules.Rules = []client.Rule{
		{
			Name:     "Papa",
			Group:    "quebec",
			Type:     "alert",
			Health:   "ok",
			Duration: new(600),
		},
	}
	output, _, _ := o.Run(constant.AlertUsage, "--rules")
	assert.StringContains(t, "for 10m0s", output)
}
