package concern_tracker

import (
	"github.com/funtimecoding/soil/pkg/service_concern/concern"
	"github.com/funtimecoding/soil/pkg/service_concern/concern_report"
	"slices"
)

func (t *Tracker) Report() *concern_report.Report {
	t.mutex.RLock()
	defer t.mutex.RUnlock()
	result := concern_report.New()
	result.Page = t.page

	for _, k := range t.kinds {
		latest := t.clock().Add(-k.MinimumAge)

		for _, s := range k.Sources {
			for _, c := range k.Concerns[s] {
				if !c.StartTime.After(latest) {
					result.Add(c)
				}
			}
		}

		if reason := uncheckedReason(k); reason != "" {
			result.Uncheck(k.Name, reason)
		}
	}

	slices.SortStableFunc(
		result.Concerns,
		func(a *concern.Concern, b *concern.Concern) int {
			return a.StartTime.Compare(b.StartTime)
		},
	)

	return result
}
