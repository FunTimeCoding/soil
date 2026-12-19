package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/types/entry_filter"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/unit/base"
	"testing"
)

func TestModelContext(t *testing.T) {
	s := base.New(t)
	c := s.Tools()
	assert.Count(t, 4, c.ListTools())
	c.MustCallTool(
		constant.AddEntry,
		map[string]any{
			constant.Action:      "restarted web server",
			constant.Actor:       "jdoe",
			constant.System:      "worker1",
			constant.Service:     "nginx",
			constant.Description: "nginx was unresponsive",
		},
	)
	listed, e := s.MaintenanceClient().GetEntries(
		t.Context(),
		entry_filter.New(),
	)
	assert.FatalOnError(t, e)
	assert.String(t, "session", listed[0].ActorKind)
	assert.StringContains(
		t,
		"1 entries",
		c.MustCallTool(constant.ListEntries, map[string]any{}),
	)
	assert.StringContains(
		t,
		"1 entries",
		c.MustCallTool(
			constant.ListEntries,
			map[string]any{constant.System: "worker1"},
		),
	)
	assert.StringContains(
		t,
		"1 entries",
		c.MustCallTool(
			constant.ListEntries,
			map[string]any{constant.Actor: "jdoe"},
		),
	)
	assert.StringContains(
		t,
		"0 entries",
		c.MustCallTool(
			constant.ListEntries,
			map[string]any{constant.System: "nonexistent"},
		),
	)
	assert.StringContains(
		t,
		"updated successfully",
		c.MustCallTool(
			constant.UpdateEntry,
			map[string]any{
				constant.Identifier: float64(1),
				constant.Action:     "cleared and documented",
			},
		),
	)
	assert.StringContains(
		t,
		"cleared and documented",
		c.MustCallTool(constant.ListEntries, map[string]any{}),
	)
	assert.StringContains(
		t,
		"deleted successfully",
		c.MustCallTool(
			constant.DeleteEntry,
			map[string]any{constant.Identifier: float64(1)},
		),
	)
	assert.StringContains(
		t,
		"0 entries",
		c.MustCallTool(constant.ListEntries, map[string]any{}),
	)
}
