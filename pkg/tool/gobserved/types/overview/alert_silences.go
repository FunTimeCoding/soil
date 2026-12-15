package overview

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/silence"
	"slices"
)

func (o *Overview) AlertSilences(a *alert.Alert) []*silence.Silence {
	var result []*silence.Silence

	for _, s := range o.Silences {
		if slices.Contains(a.SilencedBy(), s.Identifier) {
			result = append(result, s)
		}
	}

	return result
}
