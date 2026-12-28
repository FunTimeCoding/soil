package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	gw2Constant "github.com/funtimecoding/soil/pkg/gw2/constant"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/goarcdpsd/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/face"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/unit/base"
	raidTester "github.com/funtimecoding/soil/pkg/tool/goraidd/unit/service_tester"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLogReachesGoraiddWhole(t *testing.T) {
	r := base.New(t)
	o := service_tester.New(
		t,
		service_tester.WithClient(
			func() face.Client {
				return r.Client(generativeConstant.ModelContextTestToken)
			},
		),
	)
	content := string(raidTester.ZippedLog(t, strings.Repeat("juliett", 1<<20)))
	o.Write(gw2Constant.FixtureLog, content)
	assert.Count(t, 0, o.Service().SendLogs(t.Context()))
	assert.String(t, "20261024-201500.zevtc", strings.Join(r.LogFolder(), " "))
	assert.True(
		t,
		content == string(system.MustReadBytes(r.Logs, gw2Constant.FixtureLog)),
	)
}

func TestDamagedLogIsReportedOnceAndHoldsNothingUp(t *testing.T) {
	r := base.New(t)
	o := service_tester.New(
		t,
		service_tester.WithClient(
			func() face.Client {
				return r.Client(generativeConstant.ModelContextTestToken)
			},
		),
	)
	o.Write(gw2Constant.FixtureLog, "kilo")
	o.Write(
		gw2Constant.FixtureLaterLog,
		string(raidTester.ZippedLog(t, "lima")),
	)
	s := o.Service()
	failures := s.SendLogs(t.Context())
	assert.Count(t, 1, failures)
	assert.StringContains(
		t,
		"goraidd refused log 20261024-201500.zevtc",
		failures[0].Error(),
	)
	assert.String(t, "20261024-203000.zevtc", strings.Join(r.LogFolder(), " "))
	assert.Count(t, 0, s.SendLogs(t.Context()))
	o.Write(gw2Constant.FixtureLog, string(raidTester.ZippedLog(t, "mike")))
	assert.Count(t, 0, s.SendLogs(t.Context()))
	assert.Count(t, 2, r.LogFolder())
}

func TestFaultsOfLogsReachSentry(t *testing.T) {
	r := base.New(t)
	o := service_tester.New(
		t,
		service_tester.WithClient(
			func() face.Client {
				return r.Client(generativeConstant.ModelContextTestToken)
			},
		),
	)
	o.Write(gw2Constant.FixtureRawLog, "november")
	o.Write(gw2Constant.FixtureLaterLog, "oscar")
	old := time.Now().Add(-time.Hour)
	assert.NoError(
		t,
		os.Chtimes(filepath.Join(o.Logs, gw2Constant.FixtureRawLog), old, old),
	)

	for _, w := range o.Daemon().Workers() {
		w.Start(t.Context())
	}

	assert.Eventually(t, func() bool { return len(o.Reporter.Events()) == 2 })
}
