package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/integers"
	"testing"
)

func TestContains(t *testing.T) {
	assert.True(t, integers.Contains([]int{0}, 0))
	assert.False(t, integers.Contains([]int{0}, 1))
}

func TestMustInteger(t *testing.T) {
	assert.Integer(t, 0, integers.MustInteger(0))
}

func TestNextFreeNumber(t *testing.T) {
	assert.Integer(t, 0, integers.NextFree(0, []int{}))
	assert.Integer(t, 1, integers.NextFree(0, []int{0}))
	assert.Integer(t, 1, integers.NextFree(0, []int{0, 2}))
}

func TestDifference(t *testing.T) {
	assert.Any(t, []int{2, 3}, integers.Difference([]int{1, 1, 2, 3}, []int{1}))
	assert.Any(t, []int{3}, integers.Difference([]int{1, 1, 2, 3}, []int{1, 2}))
}

func TestMustInteger32(t *testing.T) {
	assert.Integer(t, 0, integers.MustInteger32(0))
}

func TestFormat(t *testing.T) {
	assert.String(t, "1", integers.Format(1))
}

func TestFormatAll(t *testing.T) {
	assert.Any(t, []string{}, integers.FormatAll([]int{}))
	assert.Any(t, []string{"1"}, integers.FormatAll([]int{1}))
	assert.Any(t, []string{"2", "3"}, integers.FormatAll([]int{2, 3}))
}
