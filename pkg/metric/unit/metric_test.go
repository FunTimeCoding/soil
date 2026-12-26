package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/metric/constant"
	"testing"
)

func TestConstant(t *testing.T) {
	assert.String(t, "METRIC_PORT", constant.PortEnvironment)
	assert.String(
		t,
		"served_request_duration_seconds",
		constant.TrafficRequestMetric,
	)
	assert.String(
		t,
		"served_streams_opened_total",
		constant.TrafficOpenedMetric,
	)
	assert.String(t, "served_streams_open", constant.TrafficOpenMetric)
}
