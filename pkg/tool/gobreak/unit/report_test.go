package unit

import (
	"bytes"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gobreak"
	"github.com/funtimecoding/soil/pkg/tool/gobreak/break_result"
	"github.com/funtimecoding/soil/pkg/tool/gobreak/constant"
	"testing"
)

func TestReportCountsTimedOutApart(t *testing.T) {
	var output bytes.Buffer
	missed := gobreak.Report(
		&output,
		[]*break_result.Result{
			break_result.New(
				"high_bound",
				constant.StatusKilled,
				constant.StatusKilled,
			),
			break_result.New(
				"endless_ratio",
				constant.StatusKilled,
				constant.StatusTimedOut,
			),
			break_result.New(
				"label_suffix",
				constant.StatusKilled,
				constant.StatusSurvived,
			),
		},
		4,
		false,
	)
	assert.Integer(t, 1, missed)
	assert.String(
		t,
		join.Empty(
			"baseline  ok  4 tests\n",
			"high_bound  killed  \n",
			"endless_ratio  timed out  \n",
			"label_suffix  survived    (expected killed)\n",
			"3 breaks, 2 as expected\n",
			"1 caught only by a timeout\n",
		),
		output.String(),
	)
}

func TestReportWithoutTimeoutLine(t *testing.T) {
	var output bytes.Buffer
	gobreak.Report(
		&output,
		[]*break_result.Result{
			break_result.New(
				"high_bound",
				constant.StatusKilled,
				constant.StatusKilled,
			),
		},
		4,
		false,
	)
	assert.String(
		t,
		"baseline  ok  4 tests\nhigh_bound  killed  \n1 breaks, 1 as expected\n",
		output.String(),
	)
}
