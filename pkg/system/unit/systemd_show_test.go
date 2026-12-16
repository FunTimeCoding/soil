package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/system/linux/systemd/helper"
	"github.com/funtimecoding/soil/pkg/system/linux/systemd/show"
	"testing"
	"time"
)

func TestParseUnixTimestamp(t *testing.T) {
	assert.Any(
		t,
		time.Unix(1797362305, 0).UTC(),
		helper.ParseTimestamp("@1797362305"),
	)
}

func TestParseEmptyTimestamp(t *testing.T) {
	assert.True(t, helper.ParseTimestamp("").IsZero())
}

func TestShowReadsFailedRun(t *testing.T) {
	r := show.Parse(
		show.OutputToMap(
			"Id=alfa.service\nLoadState=loaded\nActiveState=failed\nResult=exit-code\nExecMainExitTimestamp=@1797362305",
		),
	)
	assert.True(t, r.Known())
	assert.True(t, r.Failed())
	assert.String(t, "exit-code", r.Result)
	assert.Any(t, time.Unix(1797362305, 0).UTC(), r.ExecMainExit)
}

func TestShowReadsUnknownUnit(t *testing.T) {
	r := show.Parse(
		show.OutputToMap(
			"Id=bravo.service\nLoadState=not-found\nActiveState=inactive\nResult=success\nExecMainExitTimestamp=",
		),
	)
	assert.False(t, r.Known())
	assert.False(t, r.Failed())
	assert.True(t, r.ExecMainExit.IsZero())
}
