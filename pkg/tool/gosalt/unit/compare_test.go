package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/salt/types/dangling"
	"github.com/funtimecoding/soil/pkg/tool/gosalt/unit/command_tester"
	"testing"
)

func TestCompareFlagsIncludeOfDeletedState(t *testing.T) {
	r := command_tester.New(t).Compare("stale/init.sls", "stale/stale.conf")
	assert.False(t, r.Clean)
	assert.Strings(t, []string{"stale"}, r.DeletedStates)
	assert.Any(
		t,
		[]*dangling.Dangling{dangling.New("leftover", "stale")},
		r.NewDanglingStates,
	)
}

func TestCompareAcceptsWholeRemoval(t *testing.T) {
	r := command_tester.New(t).Compare(
		"leftover.sls",
		"stale/init.sls",
		"stale/stale.conf",
	)
	assert.True(t, r.Clean)
	assert.Strings(t, []string{"leftover", "stale"}, r.DeletedStates)
	assert.Integer(t, 0, r.After.DanglingStates)
	assert.Integer(t, 0, r.After.DanglingFiles)
}

func TestCompareFlagsDeletedUsedFile(t *testing.T) {
	r := command_tester.New(t).Compare("stale/shared.conf")
	assert.False(t, r.Clean)
	assert.Count(t, 0, r.DeletedStates)
	assert.Any(
		t,
		[]*dangling.Dangling{dangling.New("keeper", "stale/shared.conf")},
		r.NewDanglingFiles,
	)
}
