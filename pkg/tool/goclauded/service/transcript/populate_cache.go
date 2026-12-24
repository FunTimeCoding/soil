package transcript

import (
	"context"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/generative/anthropic/claude/tracker"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"os"
	"path/filepath"
	"strings"
)

func (s *Service) PopulateCache(x context.Context) error {
	states, e := s.store.TrackerStates(x)

	if e != nil {
		return e
	}

	for identifier, state := range states {
		s.cache.Set(identifier, state)
	}

	entries, f := os.ReadDir(s.harbor)

	if f != nil {
		return f
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(
			entry.Name(),
			soil.NotationLogExtension,
		) {
			continue
		}

		identifier := strings.TrimSuffix(
			entry.Name(),
			soil.NotationLogExtension,
		)
		i, g := entry.Info()

		if g != nil {
			continue
		}

		state := s.cache.GetOrCreate(identifier)

		if state.Offset == i.Size() {
			continue
		}

		path := filepath.Join(s.harbor, entry.Name())
		calls, h := tracker.Read(path, state, constant.TrackedTools)

		if h != nil && state.Offset == 0 {
			continue
		}

		if j := s.store.SaveTrackerState(x, identifier, state); j != nil {
			s.reporter.CaptureException(j)

			continue
		}

		s.recordCalls(x, identifier, calls)
	}

	return nil
}
