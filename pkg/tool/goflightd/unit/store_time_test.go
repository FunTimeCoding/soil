package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/time/window"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/model/event"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/unit/service_tester"
	"testing"
	"time"
	_ "time/tzdata"
)

func TestStoreRangeSpansFallBack(t *testing.T) {
	berlin, e := time.LoadLocation("Europe/Berlin")
	assert.NoError(t, e)
	at := time.Date(2026, 10, 25, 0, 30, 0, 0, time.UTC).In(berlin)
	s := service_tester.New(t)
	assert.NoError(
		t,
		s.Store.CreateEvent(
			t.Context(),
			event.Event{Time: at, Process: "ensembled"},
		),
	)
	events, f := s.Service().Events(
		t.Context(),
		window.New(at.Add(-time.Hour), at.Add(time.Hour)),
		100,
	)
	assert.NoError(t, f)
	assert.Integer(t, 1, len(events))
}
