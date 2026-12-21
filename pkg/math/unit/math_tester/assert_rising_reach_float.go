package math_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/math/level_crossing"
)

func (o *Tester) AssertRisingReachFloat(
	expected bool,
	past float64,
	now float64,
	threshold float64,
) {
	o.t.Helper()
	assert.Boolean(
		o.t,
		expected,
		level_crossing.RisingReach(past, now, threshold),
	)
}
