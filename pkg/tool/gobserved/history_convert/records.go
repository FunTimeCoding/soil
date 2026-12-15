package history_convert

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
	"time"
)

func Records(records []record.Record) []server.HistoryRecord {
	result := make([]server.HistoryRecord, 0, len(records))

	for _, r := range records {
		entry := server.HistoryRecord{
			Identifier:  int(r.Identifier),
			Instance:    r.Instance,
			Fingerprint: r.Fingerprint,
			Name:        r.Name,
			Severity:    r.Severity,
			Summary:     r.Summary,
			Labels:      r.Labels,
			Start:       r.Start.Format(time.RFC3339),
			Status:      server.Firing,
		}

		if r.End != nil {
			entry.End = new(r.End.Format(time.RFC3339))
			entry.Status = server.Resolved
		}

		result = append(result, entry)
	}

	return result
}
