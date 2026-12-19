package backup_web

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/relational/constant"
	"github.com/funtimecoding/soil/pkg/relational/types/backup_summary"
)

func (s *Server) summary(
	x context.Context,
	instance string,
) (*backup_summary.Summary, error) {
	v, f := s.backups.List(instance)

	if f != nil {
		return nil, f
	}

	size, e := s.backups.StoreSize(x, instance)

	if e == nil {
		return backup_summary.New(instance, size, v), nil
	}

	if classify.Reportable(e) {
		s.reporter.CaptureException(e)
	}

	failure := constant.InstanceFailing

	if unavailable.Is(e) {
		failure = constant.InstanceUnreached
	}

	return backup_summary.New(instance, 0, v).WithFailure(failure), nil
}
