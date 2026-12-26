package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/math/stage_trigger"
	"testing"
)

func TestStageTriggerFallingCross(t *testing.T) {
	var fall string
	var reduce string
	progress := stage_trigger.New()
	progress.FallingCross(
		2,
		func() {
			fall = "fall below 2"
		},
	)
	progress.FallingCross(
		1,
		func() {
			fall = "fall below 1"
		},
	)
	progress.FallingReach(
		0,
		func() {
			reduce = "reach reduce"
		},
	)
	progress.Determine(2, 1)
	assert.String(t, "fall below 2", fall)
	assert.String(t, "", reduce)
	progress.Determine(1, 0)
	assert.String(t, "fall below 1", fall)
	assert.String(t, "reach reduce", reduce)
	progress.Determine(2, 0)
	assert.String(t, "fall below 1", fall)
}
