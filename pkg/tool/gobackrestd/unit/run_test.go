package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gobackrestd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobackrestd/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gobackrestd/unit/service_tester"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"strings"
	"testing"
	"time"
)

func TestClockGaugesLastRunOfEachUnit(t *testing.T) {
	s := base.New(t)
	s.WithUnit("alfa", "failed", "exit-code", time.Unix(1797362305, 0))
	s.WithUnit("bravo", "inactive", "success", time.Unix(1797300000, 0))
	s.WithUnit("charlie", "inactive", "success", time.Time{})

	for _, w := range s.Daemon().Workers() {
		w.Start()
		w.Close()
	}

	assert.FatalOnError(
		t,
		testutil.GatherAndCompare(
			s.Metric.Registry(),
			strings.NewReader(
				`
# HELP pgbackrest_run_failed 1 when the last run of a backup unit failed
# TYPE pgbackrest_run_failed gauge
pgbackrest_run_failed{unit="alfa"} 1
pgbackrest_run_failed{unit="bravo"} 0
# HELP pgbackrest_run_timestamp_seconds Unix time the last run of a backup unit ended
# TYPE pgbackrest_run_timestamp_seconds gauge
pgbackrest_run_timestamp_seconds{unit="alfa"} 1.797362305e+09
pgbackrest_run_timestamp_seconds{unit="bravo"} 1.7973e+09
`,
			),
			constant.RunFailedMetric,
			constant.RunEndMetric,
		),
	)
}

func TestClockGaugesFailedUnitWhilePgBackRestFails(t *testing.T) {
	s := base.New(t)
	s.Source.Failure = errors.New("info failed")
	s.WithUnit("alfa", "failed", "exit-code", time.Time{})

	for _, w := range s.Daemon().Workers() {
		w.Start()
		w.Close()
	}

	assert.FatalOnError(
		t,
		testutil.GatherAndCompare(
			s.Metric.Registry(),
			strings.NewReader(
				`
# HELP pgbackrest_run_failed 1 when the last run of a backup unit failed
# TYPE pgbackrest_run_failed gauge
pgbackrest_run_failed{unit="alfa"} 1
`,
			),
			constant.RunFailedMetric,
			constant.RunEndMetric,
		),
	)
}

func TestRunsRefusesUnitSystemdDoesNotHold(t *testing.T) {
	o := service_tester.New(t)
	o.WithUnit("alfa", "inactive", "success", time.Unix(1797300000, 0))
	o.Unit = append(o.Unit, "delta")
	_, e := o.Service().Runs(t.Context())
	assert.True(t, not_found.Is(e))
	assert.String(t, "systemd holds no unit delta", e.Error())
}

func TestRunsWithoutUnitReadsNone(t *testing.T) {
	v, e := service_tester.New(t).Service().Runs(t.Context())
	assert.FatalOnError(t, e)
	assert.Integer(t, 0, len(v))
}
