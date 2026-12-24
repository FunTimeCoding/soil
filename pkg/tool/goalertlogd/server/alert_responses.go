package server

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/generated/server"
)

func alertResponses(records []record.Record) []server.AlertsResponse {
	result := make([]server.AlertsResponse, 0, len(records))

	for _, r := range records {
		entry := server.AlertsResponse{
			Identifier:  int(r.Identifier),
			Fingerprint: r.Fingerprint,
			Name:        r.Name,
			Severity:    r.Severity,
			Summary:     r.Summary,
			Labels:      r.Labels,
			Start:       r.Start.Format(constant.DateFormat),
			Status:      server.Firing,
		}

		if r.End != nil {
			entry.End = new(r.End.Format(constant.DateFormat))
			entry.Status = server.Resolved
		}

		result = append(result, entry)
	}

	return result
}
