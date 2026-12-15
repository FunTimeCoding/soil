package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/unit/command_tester"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"testing"
	"time"
)

func TestHistoryRecentPrintsRecords(t *testing.T) {
	o := command_tester.New(t)
	o.Observe.History = []client.HistoryRecord{
		{Identifier: 1, Instance: "alfa", Name: "Bravo"},
	}
	output, failure, code := o.Run(constant.HistoryUsage, "recent")
	assert.StringContains(t, `"instance":"alfa"`, output)
	assert.String(t, "", failure)
	assert.Integer(t, 0, code)
	assert.Integer(t, 1, o.Observe.Closed)
}

func TestHistoryAlertsAskForName(t *testing.T) {
	o := command_tester.New(t)
	_, _, code := o.Run(constant.HistoryUsage, "alerts", "Charlie")
	assert.Integer(t, 0, code)
	assert.Strings(t, []string{"Charlie"}, o.Observe.HistoryNamed)
}

func TestHistoryTopAsksForLastDay(t *testing.T) {
	o := command_tester.New(t)
	_, _, code := o.Run(
		constant.HistoryUsage,
		"top",
		"--end",
		"2026-12-15T10:00:00Z",
		"--count",
		"3",
	)
	assert.Integer(t, 0, code)
	assert.Count(t, 1, o.Observe.TopAsked)
	p := o.Observe.TopAsked[0]
	assert.Integer(t, 3, *p.N)
	assert.True(t, p.End.Sub(*p.Start) == 24*time.Hour)
}

func TestHistoryStatusFailureExits(t *testing.T) {
	o := command_tester.New(t)
	o.Observe.Failure = errors.New("gobserved refused")
	_, failure, code := o.Run(constant.HistoryUsage, "status")
	assert.StringContains(t, "gobserved refused", failure)
	assert.Integer(t, 1, code)
}
