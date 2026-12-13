package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/rule"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/prometheus/common/model"
	"testing"
)

func TestRule(t *testing.T) {
	actualAlert := rule.NewAlert(
		&v1.AlertingRule{Name: stringsConstant.UpperAlfa},
		&v1.RuleGroup{Name: stringsConstant.UpperBravo},
	)
	actualAlert.RawAlert = nil
	actualAlert.RawGroup = nil
	assert.Any(t, &rule.Rule{Name: "Alfa", Group: "Bravo"}, actualAlert)
	actualRecord := rule.NewRecord(
		&v1.RecordingRule{Name: stringsConstant.UpperAlfa},
		&v1.RuleGroup{Name: stringsConstant.UpperBravo},
	)
	actualRecord.RawRecord = nil
	actualRecord.RawGroup = nil
	assert.Any(t, &rule.Rule{Name: "Alfa", Group: "Bravo"}, actualRecord)
}

func TestRuleDurationIsItsFor(t *testing.T) {
	r := rule.NewAlert(
		&v1.AlertingRule{Name: stringsConstant.UpperAlfa, Duration: 600},
		&v1.RuleGroup{Name: stringsConstant.UpperBravo},
	)
	assert.Integer(t, 600, r.Duration)
}

func TestRuleReadsEveryAnnotation(t *testing.T) {
	r := rule.NewAlert(
		&v1.AlertingRule{
			Name:   stringsConstant.UpperAlfa,
			Labels: model.LabelSet{constant.SeverityKey: "warning"},
			Annotations: model.LabelSet{
				constant.SummaryKey:       "charlie",
				constant.DescriptionKey:   " delta ",
				constant.RunbookKey:       "https://echo.example",
				constant.DocumentationKey: "https://foxtrot.example",
			},
		},
		&v1.RuleGroup{Name: stringsConstant.UpperBravo},
	)
	assert.String(t, "warning", r.Severity)
	assert.String(t, "charlie", r.Summary)
	assert.String(t, "delta", r.Description)
	assert.String(t, "https://echo.example", r.Runbook)
}

func TestRuleDocumentationWhereNoRunbook(t *testing.T) {
	r := rule.NewAlert(
		&v1.AlertingRule{
			Name: stringsConstant.UpperAlfa,
			Annotations: model.LabelSet{
				constant.DocumentationKey: "https://golf.example",
			},
		},
		&v1.RuleGroup{Name: stringsConstant.UpperBravo},
	)
	assert.String(t, "https://golf.example", r.Runbook)
}
