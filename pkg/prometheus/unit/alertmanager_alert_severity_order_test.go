package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"testing"
	"time"
)

func TestSeverityOrder(t *testing.T) {
	assert.Count(
		t,
		1,
		alert.SeverityOrder(
			[]*alert.Alert{
				{Severity: constant.WarningSeverity, Start: new(time.Now())},
			},
			constant.Severities,
		),
	)
}
