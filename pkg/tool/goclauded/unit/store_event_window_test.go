package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/time/window"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/event_query"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/store_tester"
	"testing"
	"time"
)

func TestEventWindowKeepsStartAndExcludesEnd(t *testing.T) {
	s := store_tester.New(t)
	s.EnsureSession("alfa")
	assert.NoError(
		t,
		s.Store.LogEvent(t.Context(), "alfa", constant.Announce, "bravo", nil),
	)
	logged := s.Events(event_query.New().SetLimit(10).Kind(constant.Announce))
	assert.Count(t, 1, logged)
	at := logged[0].CreateTime
	ending := s.Events(
		event_query.New().
			SetLimit(10).
			Kind(constant.Announce).
			SetWindow(window.New(at.Add(-time.Hour), at)),
	)
	assert.Count(t, 0, ending)
	starting := s.Events(
		event_query.New().
			SetLimit(10).
			Kind(constant.Announce).
			SetWindow(window.New(at, at.Add(time.Hour))),
	)
	assert.Count(t, 1, starting)
}
