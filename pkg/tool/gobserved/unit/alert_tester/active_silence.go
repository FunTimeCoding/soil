package alert_tester

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/silence"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"time"
)

func ActiveSilence(
	identifier string,
	rule string,
) *silence.Silence {
	start := time.Now().Add(-time.Hour)
	end := time.Now().Add(time.Hour)
	result := silence.NewFromMatchers(&start, &end, nil)
	result.Identifier = identifier
	result.Rule = rule
	result.State = prometheusConstant.ActiveState

	return result
}
