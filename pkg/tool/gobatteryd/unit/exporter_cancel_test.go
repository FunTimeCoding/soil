package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	nutConstant "github.com/funtimecoding/soil/pkg/nut/constant"
	"github.com/funtimecoding/soil/pkg/nut/fixture"
	"github.com/funtimecoding/soil/pkg/tool/gobatteryd/unit/battery_tester"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"testing"
)

func TestCancelledTickNeverDialsBattery(t *testing.T) {
	s := fixture.NewServer(
		map[string]string{
			nutConstant.ListBatteries: nutConstant.FixtureAlfaBattery,
			"LIST VAR alfa":           nutConstant.FixtureAlfaVariables,
		},
	)
	defer s.Close()
	b := battery_tester.New(t, battery_tester.Instance("golf", s))
	b.PollCancelled(t.Context())
	count, e := testutil.GatherAndCount(
		b.Metric.Registry(),
		"battery_charge_percent",
	)
	assert.NoError(t, e)
	assert.Integer(t, 0, count)
}
