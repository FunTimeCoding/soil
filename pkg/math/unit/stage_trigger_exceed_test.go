package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/math/stage_trigger"
	"testing"
)

func TestStageTriggerExceed(t *testing.T) {
	var exceed bool
	progress := stage_trigger.New()
	progress.Exceed(
		1,
		func() {
			exceed = true
		},
	)
	exceed = false
	progress.Determine(1.1, 1.1)
	assert.Boolean(t, false, exceed)
	exceed = false
	progress.Determine(1.1, 1.2)
	assert.Boolean(t, true, exceed)
}
