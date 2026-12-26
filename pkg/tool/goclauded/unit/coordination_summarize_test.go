package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/event_query"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"testing"
)

func TestSummarizeToolStoresSummary(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("building things")
	a.Client.MustCallTool(
		constant.Summarize,
		map[string]any{constant.Body: "built the search index pipeline"},
	)
	v := s.Store.ListSummaries()
	assert.Count(t, 1, v)
	assert.String(t, a.Name(), v[0].Name)
	assert.String(t, "built the search index pipeline", v[0].Body)
}

func TestSummarizeHistoryEvent(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("building things")
	a.Client.MustCallTool(
		constant.Summarize,
		map[string]any{constant.Body: "session summary content"},
	)
	r := a.Client.MustCallTool(constant.History, map[string]any{})
	assert.StringContains(t, "summarized", r)
	assert.StringContains(t, "session summary content", r)
}

func TestSummarizeAmend(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("building things")
	a.Client.MustCallTool(
		constant.Summarize,
		map[string]any{constant.Body: "first draft"},
	)
	a.Client.MustCallTool(
		constant.Summarize,
		map[string]any{constant.Body: "revised summary with more detail"},
	)
	v := s.Store.ListSummaries()
	assert.Count(t, 1, v)
	assert.String(t, "revised summary with more detail", v[0].Body)
}

func TestSummarizeAmendOneEvent(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("building things")
	a.Client.MustCallTool(
		constant.Summarize,
		map[string]any{constant.Body: "first draft"},
	)
	a.Client.MustCallTool(
		constant.Summarize,
		map[string]any{constant.Body: "revised"},
	)
	v := s.Store.Events(event_query.New().Kind(constant.Summarize).SetLimit(10))
	assert.Count(t, 1, v)
	assert.String(t, "revised", v[0].Metadata[constant.Body])
}

func TestSummarizeWithoutHeaderUnknown(t *testing.T) {
	s := base.New(t)
	assert.StringContains(
		t,
		"sent no X-Claude-Session",
		s.ContextServer.Connect(t).MustCallToolError(
			constant.Summarize,
			map[string]any{constant.Body: "should fail"},
		),
	)
}
