package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gosalt/unit/command_tester"
	"testing"
)

func TestOwnedKeepsFilesOtherStatesUse(t *testing.T) {
	r := command_tester.New(t).Owned("dangling", "stale")
	assert.Strings(t, []string{"stale"}, r.States)
	assert.Strings(t, []string{"stale/init.sls", "stale/stale.conf"}, r.Files)
	assert.Count(t, 0, r.Unknown)
}

func TestOwnedExpandsArea(t *testing.T) {
	r := command_tester.New(t).Owned("state", "common.*", "nonexistent")
	assert.Strings(t, []string{"common", "common.child"}, r.States)
	assert.Strings(
		t,
		[]string{
			"common/child.sls",
			"common/files/banner.txt",
			"common/files/kernel.yml",
			"common/files/motd",
			"common/init.sls",
		},
		r.Files,
	)
	assert.Strings(t, []string{"nonexistent"}, r.Unknown)
}
