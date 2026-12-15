package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	gonetboxdConstant "github.com/funtimecoding/soil/pkg/tool/gonetboxd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/types/power_task"
)

func (s *Service) recordGuest(
	x context.Context,
	name string,
	status string,
	t *power_task.Task,
) {
	if s.netbox == nil {
		return
	}

	e := s.writeGuest(x, name, status)

	if e == nil {
		t.Recorded = status

		return
	}

	switch {
	case unavailable.Is(e):
		t.RecordFailure = gonetboxdConstant.RecordUnreachable
	case ambiguous.Is(e):
		t.RecordFailure = gonetboxdConstant.RecordAmbiguous
	case not_found.Is(e):
		t.RecordFailure = gonetboxdConstant.RecordNotFound
	default:
		t.RecordFailure = gonetboxdConstant.RecordFailed
	}

	if classify.Reportable(e) {
		s.reporter.CaptureException(e)

		return
	}

	s.logger.Plain("%s status not recorded: %v", name, e)
}
