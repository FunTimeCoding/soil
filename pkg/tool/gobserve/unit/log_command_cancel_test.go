package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/unit/command_tester"
	"testing"
)

func TestInterruptedLogCommandNeverReachesGobserved(t *testing.T) {
	o := command_tester.New(t)
	_, _, code := o.RunCancelled(constant.LogCommand, "alfa")
	assert.Integer(t, 1, code)
	assert.Count(t, 0, o.Observe.LogsAsked)
}
