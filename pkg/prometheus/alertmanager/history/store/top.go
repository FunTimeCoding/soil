package store

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/top"
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/time/window"
	"time"
)

func (s *Store) Top(
	x context.Context,
	n int,
	w *window.Window,
) ([]top.Record, error) {
	var rows []top.Row
	q := s.database.WithContext(x).
		Model(record.Stub()).
		Select(
			fmt.Sprintf(
				`name,
				COUNT(*) AS count,
				SUM(CASE WHEN ended_at IS NULL THEN 1 ELSE 0 END)
					AS currently_firing,
				COALESCE(AVG(%s), 0) AS average_seconds,
				MAX(severity) AS severity`,
				averageSecondsExpression(s.database.WithContext(x)),
			),
		)

	if start, started := w.Start(); started {
		q = q.Where("started_at >= ?", start)
	}

	if end, ended := w.End(); ended {
		q = q.Where("started_at < ?", end)
	}

	q = q.Group(constant.HistoryNameColumn).Order("count DESC, name")

	if n > 0 {
		q = q.Limit(n)
	}

	if e := q.Scan(&rows).Error; e != nil {
		return nil, e
	}

	result := make([]top.Record, 0, len(rows))

	for _, r := range rows {
		result = append(
			result,
			top.Record{
				Name:  r.Name,
				Count: r.Count,
				AverageDuration: time.Duration(
					r.AverageSeconds * float64(time.Second),
				),
				CurrentlyFiring: r.CurrentlyFiring,
				Severity:        r.Severity,
			},
		)
	}

	return result, nil
}
