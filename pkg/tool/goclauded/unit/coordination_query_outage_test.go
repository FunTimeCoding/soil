package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/service_tester"
	"testing"
)

func TestCompletionAnswersWhileGoquerydIsAway(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("building things")
	a.Client.MustCallTool(
		constant.EditSession,
		map[string]any{constant.Alias: "test-completion"},
	)
	s.Query.Failure = unavailable.Format("goqueryd down")
	a.Client.MustCallTool(
		constant.Complete,
		map[string]any{constant.Message: "built the thing"},
	)
	assert.Count(t, 0, s.Pushed(constant.CompletionCollection))
	assert.Count(t, 0, s.Reporter.Events())
}

func TestQueryGuardHoldsCallsOffAfterOutage(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("building things")
	a.Client.MustCallTool(
		constant.EditSession,
		map[string]any{constant.Alias: "test-completion"},
	)
	s.Query.Failure = unavailable.Format("goqueryd down")
	a.Client.MustCallTool(
		constant.Complete,
		map[string]any{constant.Message: "built the thing"},
	)
	s.Query.Failure = nil
	a.Client.MustCallTool(
		constant.Summarize,
		map[string]any{constant.Body: "the summary"},
	)
	assert.Count(t, 0, s.Pushed(constant.SummaryCollection))
}

func TestReconcileCatchesUpCompletionWriteMissed(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("building things")
	a.Client.MustCallTool(
		constant.EditSession,
		map[string]any{constant.Alias: "test-completion"},
	)
	s.Query.Failure = validation.New("refused")
	a.Client.MustCallTool(
		constant.Complete,
		map[string]any{constant.Message: "built the thing"},
	)
	assert.Count(t, 0, s.Pushed(constant.CompletionCollection))
	s.Query.Failure = nil
	s.Tick()
	pushed := s.Pushed(constant.CompletionCollection)
	assert.Count(t, 1, pushed)
	assert.String(t, "test-completion/1", pushed[0].Path)
}

func TestCatchUpSearchStopsWhenCancelled(t *testing.T) {
	s := service_tester.New(t)
	s.WriteSessionFile("alfa", "alfa-slug")
	x, cancel := context.WithCancel(t.Context())
	cancel()
	assert.Count(t, 0, s.Search.CatchUpSearch(x))
	r, e := s.Index.Search("login bug", nil, 20)
	assert.FatalOnError(t, e)
	assert.Count(t, 0, r)
}
