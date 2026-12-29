package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/raid/model/raid"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/types/raid_report"
)

func (s *Service) RaidReport(
	x context.Context,
	r *raid.Raid,
) (*raid_report.Report, error) {
	_, available, e := s.raidLogs(x, r.Identifier)

	if e != nil {
		return nil, e
	}

	file := r.Report

	if _, f := s.reportFile(file); f != nil {
		file = ""
	}

	return raid_report.New(
		file,
		r.ReportFailure,
		r.ReportRequestTime != nil,
		available,
	), nil
}
