package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/math/stage_trigger"
	"testing"
)

func TestStageTriggerRisingReach(t *testing.T) {
	var reach string
	var exceed string
	progress := stage_trigger.New()
	progress.RisingReach(
		1,
		func() {
			reach = "reach increase 1"
		},
	)
	progress.RisingReach(
		2,
		func() {
			reach = "reach increase 2"
		},
	)
	progress.ExcessStep(
		1,
		10,
		func() {
			exceed = "exceed by"
		},
	)
	progress.Determine(0, 1)
	assert.String(t, "reach increase 1", reach)
	assert.String(t, "", exceed)
	progress.Determine(1, 2)
	assert.String(t, "reach increase 2", reach)
	assert.String(t, "exceed by", exceed)
	progress.Determine(0, 2)
	assert.String(t, "reach increase 2", reach)
	reach = "untouched"
	progress.Determine(2, 3)
	assert.String(t, "untouched", reach)
}
