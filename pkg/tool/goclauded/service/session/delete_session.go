package session

import (
	"context"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/external/transcript_sweep"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/deletion_result"
	"os"
	"path/filepath"
)

func (s *Service) DeleteSession(
	x context.Context,
	identifier string,
	confirm string,
) (*deletion_result.Result, error) {
	r, e := s.deleteGate(x, identifier, confirm)

	if e != nil {
		return nil, e
	}

	result, f := s.deleteCounts(x, r)

	if f != nil {
		return nil, f
	}

	transcript := filepath.Join(
		s.harbor,
		join.Empty(identifier, soil.NotationLogExtension),
	)

	if _, g := os.Stat(transcript); g == nil {
		result.Transcript = transcript
	}

	y := context.WithoutCancel(x)

	if g := s.deleteLifetimeWindow(y, r, result); g != nil {
		return nil, g
	}

	s.client.Delete(identifier)
	result.Sources = transcript_sweep.DeleteSource(s.sources(), identifier)

	if g := s.store.DeleteSession(y, identifier); g != nil {
		return nil, g
	}

	if g := s.store.DeleteTrackerState(y, identifier); g != nil {
		return nil, g
	}

	entries, g := s.index.DeleteSession(y, identifier)

	if g != nil {
		return nil, g
	}

	result.SearchEntries = int64(entries)
	s.cache.Delete(identifier)
	s.notify()

	return result, nil
}
