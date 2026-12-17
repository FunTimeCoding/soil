package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gonetbox/unit/command_tester"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/client/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
	"strings"
	"testing"
)

func TestInterruptedListDevicesNeverListsDevices(t *testing.T) {
	c := mock_client.New()
	c.DeviceList = []*client.Device{{Identifier: 7, Name: "alfa"}}
	output, failure, code := command_tester.New(t).RunCancelled(
		c,
		"list-devices",
	)
	assert.Integer(t, 130, code)
	assert.String(t, "", failure)
	assert.False(t, strings.Contains(output, "alfa"))
}
