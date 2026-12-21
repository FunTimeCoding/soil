package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/external/bluetooth_profiler"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/unit/command_tester"
	"testing"
)

func TestBluetoothProfilerReadsDevices(t *testing.T) {
	result, e := bluetooth_profiler.New(
		command_tester.Answer(constant.BluetoothSample),
	).Devices(t.Context())
	assert.NoError(t, e)
	assert.Integer(t, 2, len(result))
	assert.String(t, "connected", result["Example Mouse"])
	assert.String(t, "disconnected", result["Example Keyboard"])
}

func TestBluetoothProfilerIgnoresInvalidOutput(t *testing.T) {
	result, e := bluetooth_profiler.New(
		command_tester.Answer("not json"),
	).Devices(t.Context())
	assert.NoError(t, e)
	assert.Integer(t, 0, len(result))
}
