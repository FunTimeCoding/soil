package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gosecurity/unit/command_tester"
	"strings"
	"testing"
)

func TestInterruptedSystemsCommandNeverListsFleet(t *testing.T) {
	o := command_tester.New(t)
	output, failure, code := o.RunCancelled(o.Fleet(), "systems")
	assert.Integer(t, 130, code)
	assert.String(t, "", failure)
	assert.False(t, strings.Contains(output, "alfa"))
}
