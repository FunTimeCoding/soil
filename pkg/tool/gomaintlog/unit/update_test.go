package unit

import (
	"bytes"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/terminal/command_end_recorder"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlog"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlog/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/types/entry_filter"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/unit/base"
	"strconv"
	"testing"
)

func TestUpdateClearsSystemPassedEmpty(t *testing.T) {
	c := base.New(t).MaintenanceClient()
	x := t.Context()
	system := "worker1"
	created, e := c.PostEntry(
		x,
		client.PostEntryRequest{
			Action: "restart",
			Actor:  "alice",
			System: &system,
		},
	)
	assert.NoError(t, e)
	var output bytes.Buffer
	command := gomaintlog.New(
		c,
		terminal.New(
			command_end_recorder.New(),
			terminal.WithStreams(&output, &output, nil),
		),
	)
	command.SetArgs(
		[]string{
			"update",
			strconv.Itoa(created.Id),
			join.Empty("--", constant.ActionFlag),
			"restart",
			join.Empty("--", constant.SystemFlag),
			"",
		},
	)
	assert.NoError(t, command.ExecuteContext(x))
	listed, f := c.GetEntries(x, entry_filter.New().System(system))
	assert.NoError(t, f)
	assert.Count(t, 0, listed)
}

func TestUpdateKeepsSystemNotPassed(t *testing.T) {
	c := base.New(t).MaintenanceClient()
	x := t.Context()
	system := "worker1"
	created, e := c.PostEntry(
		x,
		client.PostEntryRequest{
			Action: "restart",
			Actor:  "alice",
			System: &system,
		},
	)
	assert.NoError(t, e)
	var output bytes.Buffer
	command := gomaintlog.New(
		c,
		terminal.New(
			command_end_recorder.New(),
			terminal.WithStreams(&output, &output, nil),
		),
	)
	command.SetArgs(
		[]string{
			"update",
			strconv.Itoa(created.Id),
			join.Empty("--", constant.ActionFlag),
			"reboot",
		},
	)
	assert.NoError(t, command.ExecuteContext(x))
	listed, f := c.GetEntries(x, entry_filter.New().System(system))
	assert.NoError(t, f)
	assert.Count(t, 1, listed)
}
