package overview

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"
	"sort"
)

func sortAlerts(v []*alert.Alert) {
	sort.SliceStable(
		v,
		func(i, j int) bool {
			a := rank(v[i].Severity)
			b := rank(v[j].Severity)

			if a != b {
				return a < b
			}

			if v[i].Start == nil || v[j].Start == nil {
				return v[i].Start != nil
			}

			return v[i].Start.After(*v[j].Start)
		},
	)
}
