package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/prometheus/comparison"
	"testing"
)

func TestComparisonSingleConstant(t *testing.T) {
	c := comparison.Read(`rate(alfa_total[5m]) > 0.5`)
	assert.Count(t, 1, c)
	assert.String(t, "rate(alfa_total[5m])", c[0].Left)
	assert.String(t, ">", c[0].Operator)
	assert.True(t, c[0].Constant)
	assert.Float(t, 0.5, c[0].Number)
}

func TestComparisonSeriesThreshold(t *testing.T) {
	c := comparison.Read(`alfa_wanted != alfa_available`)
	assert.Count(t, 1, c)
	assert.String(t, "alfa_available", c[0].Right)
	assert.False(t, c[0].Constant)
}

func TestComparisonParenthesesUnwrapped(t *testing.T) {
	c := comparison.Read(`((sum by (bravo) (alfa)) < (7))`)
	assert.Count(t, 1, c)
	assert.String(t, "sum by (bravo) (alfa)", c[0].Left)
	assert.Float(t, 7, c[0].Number)
}

func TestComparisonEachOfSetOperators(t *testing.T) {
	c := comparison.Read(
		`alfa > 80 or bravo < 20 and charlie == 1 unless delta >= 3`,
	)
	assert.Count(t, 4, c)
	assert.String(t, "alfa", c[0].Left)
	assert.String(t, "delta", c[3].Left)
}

func TestComparisonAbsentNone(t *testing.T) {
	assert.Count(t, 0, comparison.Read(`absent(alfa)`))
}

func TestComparisonAbsentBesideComparison(t *testing.T) {
	c := comparison.Read(`alfa == 0 or absent(alfa)`)
	assert.Count(t, 1, c)
	assert.String(t, "alfa", c[0].Left)
}

func TestComparisonArithmeticNone(t *testing.T) {
	assert.Count(t, 0, comparison.Read(`alfa * 2`))
}

func TestComparisonUnreadableNone(t *testing.T) {
	assert.Count(t, 0, comparison.Read(`alfa >`))
}
