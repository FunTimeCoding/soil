package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/time/window"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/store/event"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/store/snapshot"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/unit/service_tester"
	"testing"
	"time"
)

func TestEventWindowKeepsStartAndExcludesEnd(t *testing.T) {
	at := time.Date(2026, 10, 25, 0, 30, 0, 0, time.UTC)
	s := service_tester.New(t)
	assert.FatalOnError(
		t,
		s.Store.CreateEvent(event.Event{Time: at, Process: "ensembled"}),
	)
	ending, e := s.Service().Events(window.New(at.Add(-time.Hour), at), 100)
	assert.FatalOnError(t, e)
	assert.Count(t, 0, ending)
	starting, f := s.Service().Events(window.New(at, at.Add(time.Hour)), 100)
	assert.FatalOnError(t, f)
	assert.Count(t, 1, starting)
}

func TestSnapshotWindowKeepsStartAndExcludesEnd(t *testing.T) {
	at := time.Date(2026, 10, 25, 0, 30, 0, 0, time.UTC)
	s := service_tester.New(t)
	assert.FatalOnError(
		t,
		s.Store.CreateSnapshot(snapshot.Snapshot{Time: at, Kind: "alfa"}),
	)
	ending, e := s.Service().Snapshots(window.New(at.Add(-time.Hour), at), 100)
	assert.FatalOnError(t, e)
	assert.Count(t, 0, ending)
	starting, f := s.Service().Snapshots(window.New(at, at.Add(time.Hour)), 100)
	assert.FatalOnError(t, f)
	assert.Count(t, 1, starting)
}
