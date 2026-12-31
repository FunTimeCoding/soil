package issue

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/model/error_issue"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/types/error_report"
)

func (s *Service) Record(
	x context.Context,
	r *error_report.Report,
) error {
	return s.store.RecordIssue(
		context.WithoutCancel(x),
		error_issue.New(r, s.clock()),
	)
}
