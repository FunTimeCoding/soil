package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/math/stage_trigger"
	"testing"
)

func TestStageTriggerSteadyLess(t *testing.T) {
	var below bool
	progress := stage_trigger.New()
	progress.SteadyLess(
		1,
		func() {
			below = true
		},
	)
	below = false
	progress.Determine(2, 1)
	assert.Boolean(t, false, below)
	below = false
	progress.Determine(1, 1)
	assert.Boolean(t, false, below)
	below = false
	progress.Determine(1, 0)
	assert.Boolean(t, false, below)
	below = false
	progress.Determine(0, 0)
	assert.Boolean(t, true, below)
	below = false
	progress.Determine(0, 1)
	assert.Boolean(t, false, below)
}
