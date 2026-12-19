package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/silence"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/convert/alert_convert"
	"testing"
)

func TestConvertedSilenceCarriesMatchingAndPermanent(t *testing.T) {
	s := silence.NewFromMatchers(
		new(assert.NewMinute(0)),
		new(assert.NewMinute(10)),
		nil,
	)
	s.Comment = join.Empty("tango ", prometheusConstant.PermanentTag)
	s.Matching = 3
	v := alert_convert.Silence(s)
	assert.Integer(t, 3, v.Matching)
	assert.True(t, v.Permanent)
}

func TestConvertedSilenceWithoutTagNotPermanent(t *testing.T) {
	s := silence.NewFromMatchers(
		new(assert.NewMinute(0)),
		new(assert.NewMinute(10)),
		nil,
	)
	s.Comment = "tango"
	assert.False(t, alert_convert.Silence(s).Permanent)
}
