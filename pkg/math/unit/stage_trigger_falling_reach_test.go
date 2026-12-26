package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/math/stage_trigger"
	"testing"
)

func TestStageTriggerFallingReach(t *testing.T) {
	var reach bool
	progress := stage_trigger.New()
	progress.FallingReach(
		0,
		func() {
			reach = true
		},
	)
	reach = false
	progress.Determine(1, 0)
	assert.Boolean(t, true, reach)
}
