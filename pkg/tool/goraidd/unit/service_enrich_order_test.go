package unit

import (
	"github.com/fsnotify/fsnotify"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"github.com/funtimecoding/soil/pkg/errors/dropped"
	gw2Constant "github.com/funtimecoding/soil/pkg/gw2/constant"
	"github.com/funtimecoding/soil/pkg/gw2/log_manager/log"
	"github.com/funtimecoding/soil/pkg/gw2/log_manager/response"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/store"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/unit/service_tester"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestReportBeforeItsFightIsAttachedOnceFightIsListed(t *testing.T) {
	o := service_tester.New(t)
	s := o.Service()
	report := o.WriteReport("20261024-201500", time.Now())
	assert.Count(
		t,
		0,
		s.HandleEvent(
			t.Context(),
			fsnotify.Event{Name: report, Op: fsnotify.Create},
		),
	)
	assert.Count(t, 0, o.Fights())
	service_tester.WriteLogCache(o.LogCache, "WvW/20261024-201500.zevtc")
	assert.Count(
		t,
		0,
		s.HandleEvent(
			t.Context(),
			fsnotify.Event{
				Name: filepath.Join(o.LogCache, gw2Constant.LogFile),
				Op:   fsnotify.Write,
			},
		),
	)
	assert.Strings(t, []string{"WvW/20261024-201500.zevtc"}, o.Enriched())
}

func TestReportAfterItsFightIsAttachedOnArrival(t *testing.T) {
	o := service_tester.New(t)
	s := o.Service()
	service_tester.WriteLogCache(o.LogCache, "WvW/20261024-201500.zevtc")
	assert.Count(t, 0, s.SyncLogCache(t.Context()))
	assert.Count(
		t,
		0,
		s.HandleEvent(
			t.Context(),
			fsnotify.Event{
				Name: o.WriteReport("20261024-201500", time.Now()),
				Op:   fsnotify.Create,
			},
		),
	)
	assert.Strings(t, []string{"WvW/20261024-201500.zevtc"}, o.Enriched())
}

func TestEnrichedFightsReportIsNotReadAgain(t *testing.T) {
	o := service_tester.New(t)
	s := o.Service()
	service_tester.WriteLogCache(o.LogCache, "WvW/20261024-201500.zevtc")
	assert.Count(t, 0, s.SyncLogCache(t.Context()))
	report := o.WriteReport("20261024-201500", time.Now())
	assert.Count(t, 0, s.EnrichFights(t.Context()))
	assert.Count(t, 1, o.Enriched())
	assert.NoError(t, os.WriteFile(report, []byte("{"), 0o600))
	assert.Count(t, 0, s.EnrichFights(t.Context()))
}

func TestUnreadableReportIsReportedOnceUnderItsName(t *testing.T) {
	o := service_tester.New(t)
	s := o.Service()
	service_tester.WriteLogCache(o.LogCache, "WvW/20261024-201500.zevtc")
	assert.Count(t, 0, s.SyncLogCache(t.Context()))
	report := o.WriteReport("20261024-201500", time.Now())
	assert.NoError(t, os.WriteFile(report, []byte(`{"players":[`), 0o600))
	failed := s.EnrichFights(t.Context())
	assert.Count(t, 1, failed)
	assert.StringContains(t, filepath.Base(report), failed[0].Error())
	assert.True(t, classify.Reportable(failed[0]))
	assert.False(t, dropped.Is(failed[0]))
	assert.Count(t, 0, s.EnrichFights(t.Context()))
	o.WriteReport("20261024-201500", time.Now().Add(time.Minute))
	assert.Count(t, 0, s.EnrichFights(t.Context()))
	assert.Count(t, 1, o.Enriched())
}

func TestReportGoesToZippedLogNotItsRawTwin(t *testing.T) {
	o := service_tester.New(t)
	s := o.Service()
	added, e := store.New(o.Mapper()).SaveLogEntries(
		t.Context(),
		log.NewSlice(
			[]*response.Log{
				{FileName: "WvW/20261024-201500"},
				{FileName: "WvW/20261024-201500.zevtc"},
			},
		),
	)
	assert.NoError(t, e)
	assert.Integer(t, 2, added)
	o.WriteReport("20261024-201500", time.Now())
	assert.Count(t, 0, s.EnrichFights(t.Context()))
	assert.Strings(t, []string{"WvW/20261024-201500.zevtc"}, o.Enriched())
}

func TestCleanupLeavesFolderOfUnfinishedReports(t *testing.T) {
	o := service_tester.New(t)
	folder := filepath.Join(o.Elite, "unfinished")
	assert.NoError(t, os.Mkdir(folder, 0o700))
	old := time.Now().AddDate(0, 0, -30)
	assert.NoError(t, os.Chtimes(folder, old, old))
	assert.Count(t, 0, o.Service().Cleanup(t.Context()))
	_, e := os.Stat(folder)
	assert.NoError(t, e)
}
