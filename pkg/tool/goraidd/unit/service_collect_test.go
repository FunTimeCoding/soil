package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/gw2/log_manager/log"
	"github.com/funtimecoding/soil/pkg/gw2/log_manager/response"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/store"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/unit/service_tester"
	"io/fs"
	"testing"
)

func TestSyncingLogCacheRecordsEachFightOnce(t *testing.T) {
	o := service_tester.New(t)
	service_tester.WriteLogCache(
		o.LogCache,
		"20261024-201500.zevtc",
		"20261024-203000.zevtc",
	)
	s := o.Service()
	s.SyncLogCache(t.Context())
	s.SyncLogCache(t.Context())
	assert.Count(t, 2, o.Fights())
}

func TestRecordedFightIsNotCountedAsNewAgain(t *testing.T) {
	m := lite.NewMemory()
	migrate.AutoMigrate(m)
	s := store.New(m)
	logs := log.NewSlice(
		[]*response.Log{{FileName: "20261024-201500.zevtc", MapIdentifier: 38}},
	)
	first, e := s.SaveLogEntries(t.Context(), logs)
	assert.NoError(t, e)
	assert.Integer(t, 1, first)
	again, f := s.SaveLogEntries(t.Context(), logs)
	assert.NoError(t, f)
	assert.Integer(t, 0, again)
}

func TestServiceStartsWithoutLogCache(t *testing.T) {
	o := service_tester.New(t)
	s := o.Service()
	assert.Count(t, 0, o.Fights())
	failures := s.SyncLogCache(t.Context())
	assert.Count(t, 1, failures)
	assert.True(t, errors.Is(failures[0], fs.ErrNotExist))
}
