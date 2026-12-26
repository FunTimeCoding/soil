package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/math/stage_trigger"
	"testing"
)

func TestStageTriggerSteadyGreater(t *testing.T) {
	var above bool
	progress := stage_trigger.New()
	progress.SteadyGreater(
		1,
		func() {
			above = true
		},
	)
	above = false
	progress.Determine(0, 1)
	assert.Boolean(t, false, above)
	above = false
	progress.Determine(1, 1)
	assert.Boolean(t, false, above)
	above = false
	progress.Determine(1, 2)
	assert.Boolean(t, false, above)
	above = false
	progress.Determine(2, 2)
	assert.Boolean(t, true, above)
}
