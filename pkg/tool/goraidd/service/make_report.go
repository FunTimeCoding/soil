package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/raid/model/raid"
)

func (s *Service) makeReport(
	x context.Context,
	r *raid.Raid,
	names []string,
) error {
	s.logger.Structured(
		"raid_report_start",
		"raid",
		r.Identifier,
		"fights",
		len(names),
	)
	file, e := s.generateReport(x, names, &r.Date)

	if x.Err() != nil || unavailable.Is(e) {
		return e
	}

	if e != nil {
		if f := s.store.SaveReportFailure(x, r.Identifier, e.Error()); f != nil {
			return f
		}

		return e
	}

	s.logger.Structured("raid_report_made", "raid", r.Identifier, "file", file)

	return s.store.SaveReport(x, r.Identifier, file)
}
