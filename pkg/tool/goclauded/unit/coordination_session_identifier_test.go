package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/event_query"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"testing"
)

func TestEventSessionIdentifier(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("working")
	a.Client.MustCallTool(
		constant.Moment,
		map[string]any{constant.Line: "a moment"},
	)
	a.Client.MustCallTool(
		constant.Complete,
		map[string]any{constant.Message: "done"},
	)

	for _, e := range s.Store.Events(event_query.New().SetLimit(10)) {
		if e.Kind == "register" {
			continue
		}

		assert.True(t, e.SessionIdentifier != "")
	}
}

func TestSummarySessionIdentifier(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("working")
	a.Client.MustCallTool(
		constant.Summarize,
		map[string]any{constant.Body: "session summary"},
	)
	v := s.Store.ListSummaries()
	assert.Count(t, 1, v)
	assert.True(t, v[0].SessionIdentifier != "")
}

func TestCompletionSessionIdentifier(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("working")
	a.Client.MustCallTool(
		constant.Complete,
		map[string]any{constant.Message: "done"},
	)
	var found bool

	for _, c := range s.Store.RecentCompletions() {
		if c.Kind == constant.Complete {
			assert.True(t, c.SessionIdentifier != "")
			found = true
		}
	}

	assert.True(t, found)
}
