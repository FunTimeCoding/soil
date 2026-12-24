package unit

import (
	"github.com/funtimecoding/soil/pkg/math/ranges"
	"github.com/funtimecoding/soil/pkg/math/unit/math_tester"
	"testing"
)

func TestRangeContainsOpen(t *testing.T) {
	m := math_tester.New(t)
	unitRange := ranges.Range{L: 0, R: 1}
	m.AssertOpen(false, 0, unitRange)
	m.AssertOpen(true, 0.01, unitRange)
	m.AssertOpen(true, 0.99, unitRange)
	m.AssertOpen(false, 1, unitRange)
	m.AssertOpen(false, 1.01, unitRange)
}
