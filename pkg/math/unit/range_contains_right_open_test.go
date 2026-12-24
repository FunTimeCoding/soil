package unit

import (
	"github.com/funtimecoding/soil/pkg/math/ranges"
	"github.com/funtimecoding/soil/pkg/math/unit/math_tester"
	"testing"
)

func TestRangeContainsRightOpen(t *testing.T) {
	m := math_tester.New(t)
	unitRange := ranges.Range{L: 0, R: 1}
	m.AssertRightOpen(true, 0, unitRange)
	m.AssertRightOpen(true, 0.01, unitRange)
	m.AssertRightOpen(true, 0.99, unitRange)
	m.AssertRightOpen(false, 1, unitRange)
	m.AssertRightOpen(false, 1.01, unitRange)
}
