package math_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/math/level_crossing"
)

func (o *Tester) AssertFallingCrossInteger(
	expected bool,
	past int,
	now int,
	threshold int,
) {
	o.t.Helper()
	assert.Boolean(
		o.t,
		expected,
		level_crossing.FallingCross(past, now, threshold),
	)
}
