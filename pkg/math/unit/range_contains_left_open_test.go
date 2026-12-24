package unit

import (
	"github.com/funtimecoding/soil/pkg/math/ranges"
	"github.com/funtimecoding/soil/pkg/math/unit/math_tester"
	"testing"
)

func TestRangeContainsLeftOpen(t *testing.T) {
	m := math_tester.New(t)
	unitRange := ranges.Range{L: 0, R: 1}
	m.AssertLeftOpen(false, 0, unitRange)
	m.AssertLeftOpen(true, 0.01, unitRange)
	m.AssertLeftOpen(true, 0.99, unitRange)
	m.AssertLeftOpen(true, 1, unitRange)
	m.AssertLeftOpen(false, 1.01, unitRange)
}
