package memory

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"time"
)

func (s *Service) ForwardImpression(
	x context.Context,
	content string,
	source string,
	captureTime time.Time,
) {
	e := s.saveImpression(x, content, source, captureTime)

	if e == nil {
		return
	}

	if !unavailable.Is(e) {
		s.reportRefusedImpression(e, content, source, captureTime)

		return
	}

	if f := s.store.QueueImpression(x, source, content, captureTime); f != nil {
		s.reporter.CaptureException(f)
	}
}
