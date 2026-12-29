package store

import (
	"context"
	"time"
)

func (s *Store) RequestReport(
	x context.Context,
	identifier uint,
	at time.Time,
) error {
	return s.updateReport(
		x,
		identifier,
		map[string]any{"report_request_time": at, "report_failure": ""},
	)
}
