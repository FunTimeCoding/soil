package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/math/stage_trigger"
	"testing"
)

func TestStageTriggerSteadyEqual(t *testing.T) {
	var at bool
	progress := stage_trigger.New()
	progress.SteadyEqual(
		1,
		func() {
			at = true
		},
	)
	at = false
	progress.Determine(0, 1)
	assert.Boolean(t, false, at)
	at = false
	progress.Determine(1, 1)
	assert.Boolean(t, true, at)
}
