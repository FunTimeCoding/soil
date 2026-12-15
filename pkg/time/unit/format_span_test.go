package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	soilTime "github.com/funtimecoding/soil/pkg/time"
	"testing"
	"time"
)

func TestFormatSpanByMagnitude(t *testing.T) {
	assert.String(t, "-", soilTime.FormatSpan(0))
	assert.String(t, "45s", soilTime.FormatSpan(45*time.Second))
	assert.String(t, "12m", soilTime.FormatSpan(12*time.Minute+20*time.Second))
	assert.String(t, "1h35m", soilTime.FormatSpan(95*time.Minute))
	assert.String(t, "2d3h", soilTime.FormatSpan(51*time.Hour))
}
