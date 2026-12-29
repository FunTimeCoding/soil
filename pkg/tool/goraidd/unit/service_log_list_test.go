package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/unit/service_tester"
	"testing"
	"time"
)

func TestRawLogInListIsNoFight(t *testing.T) {
	o := service_tester.New(t)
	service_tester.WriteLogCache(
		o.LogCache,
		"/app/logs/20261024-201500",
		"/app/logs/20261024-201500.zevtc",
		"/app/logs/20261024-203000.tmp/20261024-203000",
	)
	assert.Count(t, 0, o.Service().SyncLogCache(t.Context()))
	fights := o.Fights()
	assert.Count(t, 1, fights)
	assert.String(t, "/app/logs/20261024-201500.zevtc", fights[0].Filename)
}

func TestListedFightKeepsLocalTimeOfItsName(t *testing.T) {
	zone := time.Local
	time.Local = time.FixedZone("alfa", 7200)
	t.Cleanup(func() { time.Local = zone })
	o := service_tester.New(t)
	service_tester.WriteLogCache(o.LogCache, "20261024-201500.zevtc")
	assert.Count(t, 0, o.Service().SyncLogCache(t.Context()))
	assert.String(
		t,
		"2026-10-24T18:15:00Z",
		o.Fights()[0].Timestamp.UTC().Format(time.RFC3339),
	)
}
