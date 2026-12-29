package store

import "context"

func (s *Store) SaveReportFailure(
	x context.Context,
	identifier uint,
	failure string,
) error {
	return s.updateReport(
		x,
		identifier,
		map[string]any{
			"report_failure":      failure,
			"report_request_time": nil,
		},
	)
}
