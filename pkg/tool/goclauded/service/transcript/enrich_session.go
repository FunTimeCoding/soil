package transcript

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/anthropic/claude/tracker"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func (s *Service) EnrichSession(x context.Context, identifier string) {
	path := s.transcriptPath(identifier)
	state := s.cache.GetOrCreate(identifier)
	calls, e := tracker.Read(path, state, constant.TrackedTools)

	if e != nil {
		s.reporter.CaptureException(e)

		if state.Offset == 0 {
			return
		}
	}

	if f := s.store.SaveTrackerState(x, identifier, state); f != nil {
		s.reporter.CaptureException(f)

		return
	}

	if g := s.RefreshSession(x, identifier, state); g != nil {
		s.reporter.CaptureException(g)
	}

	s.recordCalls(x, identifier, calls)

	if h := s.index.Append(x, identifier, path); h != nil {
		s.reporter.CaptureException(h)
	}
}
