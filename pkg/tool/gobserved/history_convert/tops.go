package history_convert

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/top"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
)

func Tops(records []top.Record) []server.HistoryTop {
	result := make([]server.HistoryTop, 0, len(records))

	for _, c := range records {
		result = append(
			result,
			server.HistoryTop{
				Name:            c.Name,
				Count:           c.Count,
				AverageDuration: c.AverageDuration.String(),
				CurrentlyFiring: c.CurrentlyFiring,
				Severity:        c.Severity,
			},
		)
	}

	return result
}
