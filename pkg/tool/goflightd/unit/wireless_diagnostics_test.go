package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/external/wireless_diagnostics"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/unit/command_tester"
	"testing"
)

func TestWirelessDiagnosticsReadsSections(t *testing.T) {
	result, e := wireless_diagnostics.New(
		command_tester.Answer(constant.WirelessSample),
	).Readings(t.Context())
	assert.NoError(t, e)
	assert.Integer(t, 6, len(result))
	assert.String(t, "en0 (Wi-Fi)", result["network.Primary IPv4"])
	assert.String(t, "aa:bb:cc:dd:ee:ff", result["wifi.MAC Address"])
	assert.String(t, "-45 dBm", result["wifi.RSSI"])
	assert.String(t, "5g44/80", result["wifi.Channel"])
	assert.String(t, "Yes", result["awdl.AWDL Enabled"])
	assert.String(
		t,
		"{(44, 80MHz), (6, 20MHz)}",
		result["awdl.Channel Sequence"],
	)
}

func TestWirelessDiagnosticsSkipsPreamble(t *testing.T) {
	result, e := wireless_diagnostics.New(
		command_tester.Answer("Total Time : ignored\n"),
	).Readings(t.Context())
	assert.NoError(t, e)
	assert.Integer(t, 0, len(result))
}
