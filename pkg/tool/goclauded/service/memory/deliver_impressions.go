package memory

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
)

func (s *Service) DeliverImpressions(x context.Context) []error {
	pending, e := s.store.PendingImpressions(x)

	if e != nil {
		return []error{e}
	}

	for _, p := range pending {
		if x.Err() != nil {
			return nil
		}

		f := s.saveImpression(x, p.Content, p.Source, p.CaptureTime)

		if unavailable.Is(f) {
			return nil
		}

		if f != nil {
			s.reportRefusedImpression(f, p.Content, p.Source, p.CaptureTime)
		}

		if g := s.store.DeleteImpression(
			context.WithoutCancel(x),
			p.Identifier,
		); g != nil {
			return []error{g}
		}
	}

	return nil
}
