package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	gw2Constant "github.com/funtimecoding/soil/pkg/gw2/constant"
	"github.com/funtimecoding/soil/pkg/tool/goarcdpsd/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/generated/client"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestOnlyMissingLogsAreSent(t *testing.T) {
	o := service_tester.New(t)
	o.Raid.LogFiles = []client.LogFile{{Name: gw2Constant.FixtureLog, Size: 4}}
	o.Write(gw2Constant.FixtureLog, "alfa")
	o.Write(gw2Constant.FixtureLaterLog, "bravo")
	s := o.Service()
	assert.Count(t, 0, s.SendLogs(t.Context()))
	assert.String(
		t,
		"20261024-201500.zevtc 20261024-203000.zevtc",
		o.Received(),
	)
	assert.Count(t, 0, s.SendLogs(t.Context()))
	assert.Count(t, 2, o.Raid.LogFiles)
}

func TestLogThatDiffersInSizeIsSentAgain(t *testing.T) {
	o := service_tester.New(t)
	o.Raid.LogFiles = []client.LogFile{{Name: gw2Constant.FixtureLog, Size: 3}}
	o.Write(gw2Constant.FixtureLog, "alfa")
	assert.Count(t, 0, o.Service().SendLogs(t.Context()))
	assert.Count(t, 2, o.Raid.LogFiles)
}

func TestEmptyZipWaitsForItsContent(t *testing.T) {
	o := service_tester.New(t)
	o.Write(gw2Constant.FixtureLog, "")
	s := o.Service()
	assert.Count(t, 0, s.SendLogs(t.Context()))
	assert.String(t, "", o.Received())
	o.Write(gw2Constant.FixtureLog, "papa")
	assert.Count(t, 0, s.SendLogs(t.Context()))
	assert.String(t, "20261024-201500.zevtc", o.Received())
}

func TestUnfinishedFilesAreNeverSent(t *testing.T) {
	o := service_tester.New(t)

	for _, name := range []string{
		gw2Constant.FixtureRawLog,
		"20261024-201500.tmp.zip",
		"charlie.zevtc",
		"arcdps.log",
	} {
		o.Write(name, "delta")
	}

	assert.Count(t, 0, o.Service().SendLogs(t.Context()))
	assert.String(t, "", o.Received())
}

func TestLogNeverZippedIsReportedOnce(t *testing.T) {
	o := service_tester.New(t)
	o.Write(gw2Constant.FixtureRawLog, "echo")
	s := o.Service()
	assert.Count(t, 0, s.SendLogs(t.Context()))
	o.Time = o.Time.Add(6 * time.Minute)
	failures := s.SendLogs(t.Context())
	assert.Count(t, 1, failures)
	assert.StringContains(
		t,
		"never zipped log 20261024-201500",
		failures[0].Error(),
	)
	assert.Count(t, 0, s.SendLogs(t.Context()))
}

func TestRawLogBesideItsZipIsNoFault(t *testing.T) {
	o := service_tester.New(t)
	o.Write(gw2Constant.FixtureRawLog, "foxtrot")
	o.Write(gw2Constant.FixtureLog, "golf")
	o.Time = o.Time.Add(time.Hour)
	assert.Count(t, 0, o.Service().SendLogs(t.Context()))
	assert.String(t, "20261024-201500.zevtc", o.Received())
}

func TestLogsWaitWhileGoraiddIsAway(t *testing.T) {
	o := service_tester.New(t)
	o.Write(gw2Constant.FixtureLog, "hotel")
	o.Raid.Failure = outage_tester.RefusedDial()
	s := o.Service()
	failures := s.SendLogs(t.Context())
	assert.Count(t, 1, failures)
	assert.True(t, unavailable.Is(failures[0]))
	o.Raid.Failure = nil
	assert.Eventually(
		t,
		func() bool { return len(s.SendLogs(t.Context())) == 0 },
	)
	assert.String(t, "20261024-201500.zevtc", o.Received())
}

func TestMissingFolderIsError(t *testing.T) {
	o := service_tester.New(t)
	assert.NoError(t, os.Remove(o.Logs))
	assert.Count(t, 1, o.Service().SendLogs(t.Context()))
}

func TestFinishedZipIsSentAtOnce(t *testing.T) {
	o := service_tester.New(t)

	for _, w := range o.Daemon().Workers() {
		w.Start(t.Context())
	}

	time.Sleep(100 * time.Millisecond)
	assert.String(t, "", o.Received())
	o.Write("20261024-201500.tmp.zip", "india")
	assert.NoError(
		t,
		os.Rename(
			filepath.Join(o.Logs, "20261024-201500.tmp.zip"),
			filepath.Join(o.Logs, gw2Constant.FixtureLog),
		),
	)
	assert.Eventually(
		t,
		func() bool { return o.Received() == gw2Constant.FixtureLog },
	)
	assert.Count(t, 0, o.Reporter.Events())
}
