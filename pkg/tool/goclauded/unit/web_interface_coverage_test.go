package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/generative/anthropic/claude/session"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/coverage_tester"
	"github.com/funtimecoding/soil/pkg/web/markup_tester"
	"testing"
	"time"
)

func TestCoverageRowOpensItsToolsInPlace(t *testing.T) {
	s := base.New(t)
	s.Peers.Client.AddSession(session.New("session-a"))
	s.Peers.Client.AddToolCall(
		"session-a",
		coverage_tester.Call(
			"mcp__alfa__status",
			time.Now().Add(-time.Hour).Format(time.RFC3339Nano),
		),
	)
	page := s.ContextServer.Body(t, constant.CoveragePath)
	markup_tester.New(t).AssertCount(1, page, "tbody tr.opening-row")
	markup_tester.New(t).AssertCount(0, page, "table table")
	markup_tester.New(t).AssertAttribute(
		"/coverage/open?server=alfa",
		page,
		"tr.opening-row",
		"hx-get",
	)
	opened := s.ContextServer.Body(t, "/coverage/open?server=alfa")
	assert.StringContains(t, `class="opening-detail"><td colspan="6">`, opened)
	markup_tester.New(t).AssertText("status", opened, "table td:first-child")
	markup_tester.New(t).AssertAttribute(
		"/coverage/close?server=alfa",
		opened,
		"template tr.opening-row",
		"hx-get",
	)
	closed := s.ContextServer.Body(t, "/coverage/close?server=alfa")
	assert.StringContains(t, `hidden="hidden"></tr>`, closed)
	markup_tester.New(t).AssertAttribute(
		"/coverage/open?server=alfa",
		closed,
		"template tr.opening-row",
		"hx-get",
	)
	gone := s.ContextServer.Body(t, "/coverage/open?server=gone")
	markup_tester.New(t).AssertAttribute(
		"delete",
		gone,
		"template tr",
		"hx-swap-oob",
	)
}

func TestCoverageRegisteredToolsLeaveTestdataOut(t *testing.T) {
	s := base.New(t)
	root := s.CoverageRoot()
	files := system_tester.New(t)
	files.Write(
		root,
		".goaudit.yaml",
		"model_context:\n  alfa: pkg/tool/goalfad\n",
	)
	files.Write(
		root,
		"pkg/tool/goalfad/model_context/register.go",
		"package model_context\n\nfunc register() {\n\tadd(mcp.NewTool(\"alfa_search\"))\n}\n",
	)
	files.Write(
		root,
		"pkg/tool/goalfad/model_context/testdata/register.go",
		"package model_context\n\nfunc register() {\n\tadd(mcp.NewTool(\"alfa_fixture\"))\n}\n",
	)
	opened := s.ContextServer.Body(t, "/coverage/open?server=alfa")
	assert.StringContains(t, "search", opened)
	assert.StringNotContains(t, "fixture", opened)
}
