package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/source/index"
	"github.com/funtimecoding/soil/pkg/source/unit/kind_tester"
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
	"testing"
)

func TestMarkedAfterMarkForSameNameAndBuild(t *testing.T) {
	directory := kind_tester.New(t).Module()
	store := t.TempDir()
	first := index.New(store, warm_forest.New(), directory).WithFingerprint(
		"alfa",
	)
	assert.False(t, first.Marked("bravo", "charlie"))
	first.Mark("bravo", "charlie")
	again := index.New(store, warm_forest.New(), directory).WithFingerprint(
		"alfa",
	)
	assert.True(t, again.Marked("bravo", "charlie"))
	assert.False(t, again.Marked("delta", "charlie"))
	assert.False(t, again.Marked("bravo", "echo"))
	other := index.New(store, warm_forest.New(), directory).WithFingerprint(
		"foxtrot",
	)
	assert.False(t, other.Marked("bravo", "charlie"))
}
