package store

import "context"

func (s *Store) SaveReport(
	x context.Context,
	identifier uint,
	file string,
) error {
	return s.updateReport(
		x,
		identifier,
		map[string]any{
			"report":              file,
			"report_failure":      "",
			"report_request_time": nil,
		},
	)
}
