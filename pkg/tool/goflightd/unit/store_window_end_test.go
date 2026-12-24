package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/time/window"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/model/event"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/model/snapshot"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/unit/service_tester"
	"testing"
	"time"
)

func TestEventWindowKeepsStartAndExcludesEnd(t *testing.T) {
	at := time.Date(2026, 10, 25, 0, 30, 0, 0, time.UTC)
	s := service_tester.New(t)
	assert.NoError(
		t,
		s.Store.CreateEvent(
			t.Context(),
			event.Event{Time: at, Process: "ensembled"},
		),
	)
	ending, e := s.Service().Events(
		t.Context(),
		window.New(at.Add(-time.Hour), at),
		100,
	)
	assert.NoError(t, e)
	assert.Count(t, 0, ending)
	starting, f := s.Service().Events(
		t.Context(),
		window.New(at, at.Add(time.Hour)),
		100,
	)
	assert.NoError(t, f)
	assert.Count(t, 1, starting)
}

func TestSnapshotWindowKeepsStartAndExcludesEnd(t *testing.T) {
	at := time.Date(2026, 10, 25, 0, 30, 0, 0, time.UTC)
	s := service_tester.New(t)
	assert.NoError(
		t,
		s.Store.CreateSnapshot(
			t.Context(),
			snapshot.Snapshot{Time: at, Kind: "alfa"},
		),
	)
	ending, e := s.Service().Snapshots(
		t.Context(),
		window.New(at.Add(-time.Hour), at),
		100,
	)
	assert.NoError(t, e)
	assert.Count(t, 0, ending)
	starting, f := s.Service().Snapshots(
		t.Context(),
		window.New(at, at.Add(time.Hour)),
		100,
	)
	assert.NoError(t, f)
	assert.Count(t, 1, starting)
}
