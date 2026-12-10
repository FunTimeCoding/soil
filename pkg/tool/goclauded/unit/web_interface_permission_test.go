package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/generative/anthropic/claude/session"
	"github.com/funtimecoding/soil/pkg/generative/anthropic/claude/tool_call"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/permission_tester"
	"github.com/funtimecoding/soil/pkg/web/markup_tester"
	"strings"
	"testing"
	"time"
)

func TestPermissionsPageRanksBlockerWithItsCommands(t *testing.T) {
	t.Setenv(soil.HomeEnvironment, t.TempDir())
	s := base.New(t)
	project := t.TempDir()
	permission_tester.New(t).Settings(
		project,
		"settings.local.json",
		"Bash(ls:*)",
	)
	e := session.New("session-a")
	e.WorkDirectory = project
	s.Peers.Client.AddSession(e)
	c := tool_call.New(
		"Bash",
		"toolu_a",
		time.Now().Add(-time.Hour).Format(time.RFC3339Nano),
	)
	c.Detail = "sort x"
	c.PermissionDecision = "accept"
	c.PermissionSource = "user_temporary"
	c.PermissionReason = "bashMiss:no-rule-match"
	s.Peers.Client.AddToolCall("session-a", c)
	page := s.ContextServer.Body(t, constant.PermissionsPath)
	markup_tester.New(t).AssertCount(1, page, "tbody tr.opening-row")
	markup_tester.New(t).AssertText(
		"no-rule-match",
		page,
		"tbody tr.opening-row td:nth-child(4)",
	)
	markup_tester.New(t).AssertCount(0, page, "pre")
	assert.StringContains(t, "1 prompts", page)
	markup_tester.New(t).AssertAttribute(
		"/permissions/open?blocker=sort",
		page,
		"tr.opening-row",
		"hx-get",
	)
	opened := s.ContextServer.Body(t, "/permissions/open?blocker=sort")
	assert.StringContains(t, `class="opening-detail"><td colspan="5">`, opened)
	markup_tester.New(t).AssertText("sort x", opened, "pre")
	markup_tester.New(t).AssertAttribute(
		"/permissions/close?blocker=sort",
		opened,
		"template tr.opening-row",
		"hx-get",
	)
	closed := s.ContextServer.Body(t, "/permissions/close?blocker=sort")
	markup_tester.New(t).AssertCount(0, closed, "pre")
	markup_tester.New(t).AssertAttribute(
		"/permissions/open?blocker=sort",
		closed,
		"template tr.opening-row",
		"hx-get",
	)
}

func TestPermissionsRowGoneFromReportLeavesPage(t *testing.T) {
	t.Setenv(soil.HomeEnvironment, t.TempDir())
	s := base.New(t)
	gone := s.ContextServer.Body(t, "/permissions/open?blocker=sort")
	markup_tester.New(t).AssertAttribute(
		"delete",
		gone,
		"template tr",
		"hx-swap-oob",
	)
	assert.StringContains(t, `<tr id="blocker-`, gone)
}

func TestPermissionsPageCutsLongCommand(t *testing.T) {
	t.Setenv(soil.HomeEnvironment, t.TempDir())
	s := base.New(t)
	project := t.TempDir()
	permission_tester.New(t).Settings(
		project,
		"settings.local.json",
		"Bash(ls:*)",
	)
	e := session.New("session-a")
	e.WorkDirectory = project
	s.Peers.Client.AddSession(e)
	c := tool_call.New(
		"Bash",
		"toolu_a",
		time.Now().Add(-time.Hour).Format(time.RFC3339Nano),
	)
	c.Detail = join.Empty("sort ", strings.Repeat("a", 500))
	c.PermissionSource = "user_temporary"
	s.Peers.Client.AddToolCall("session-a", c)
	markup_tester.New(t).AssertText(
		join.Empty("sort ", strings.Repeat("a", 395), "…"),
		s.ContextServer.Body(t, "/permissions/open?blocker=sort"),
		"pre",
	)
}

func TestPermissionsPageSaysWhenNothingPrompted(t *testing.T) {
	t.Setenv(soil.HomeEnvironment, t.TempDir())
	s := base.New(t)
	page := s.ContextServer.Body(t, constant.PermissionsPath)
	assert.StringContains(t, "No permission prompts in this window.", page)
	markup_tester.New(t).AssertCount(0, page, "tr.opening-row")
}
