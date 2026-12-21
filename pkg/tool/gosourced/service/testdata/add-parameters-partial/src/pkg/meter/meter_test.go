package meter_test

import (
	"example/pkg/meter"
	"testing"
)

func TestPoll(t *testing.T) {
	(&meter.Meter{}).Poll()
}

func TestLabel(t *testing.T) {
	_ = meter.Label()
}
