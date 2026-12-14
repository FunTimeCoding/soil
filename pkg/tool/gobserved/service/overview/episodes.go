package overview

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/alert_history"
	"github.com/prometheus/alertmanager/api/v2/models"
	"github.com/prometheus/common/model"
	"slices"
	"time"
)

func episodes(
	matrix model.Matrix,
	alert models.LabelSet,
	step time.Duration,
	end time.Time,
) []*alert_history.Episode {
	var result []*alert_history.Episode

	for _, stream := range matrix {
		labels := episodeLabels(stream.Metric)
		own := carries(alert, stream.Metric)
		var current *alert_history.Episode

		for _, p := range stream.Values {
			at := p.Timestamp.Time()

			if current != nil && at.Sub(current.End) <= step {
				current.End = at

				continue
			}

			current = alert_history.NewEpisode(at.Add(-step), at, labels)
			current.Own = own
			result = append(result, current)
		}

		if current != nil && current.End.Add(step).After(end) {
			current.Firing = true
		}
	}

	slices.SortStableFunc(
		result,
		func(a *alert_history.Episode, b *alert_history.Episode) int {
			return b.Start.Compare(a.Start)
		},
	)

	return result
}
