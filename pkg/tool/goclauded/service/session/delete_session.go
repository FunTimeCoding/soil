package session

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/sweep"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/deletion_result"
	"os"
	"path/filepath"
)

func (s *Service) DeleteSession(
	identifier string,
	confirm string,
) (*deletion_result.Result, error) {
	r, e := s.deleteGate(identifier, confirm)

	if e != nil {
		return nil, e
	}

	result, f := s.deleteCounts(r)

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

	if g := s.deleteLifetimeWindow(r, result); g != nil {
		return nil, g
	}

	s.client.Delete(identifier)
	result.Sources = sweep.DeleteSource(s.sources(), identifier)

	if g := s.store.DeleteSession(identifier); g != nil {
		return nil, g
	}

	if g := s.store.DeleteTrackerState(identifier); g != nil {
		return nil, g
	}

	entries, g := s.index.DeleteSession(identifier)

	if g != nil {
		return nil, g
	}

	result.SearchEntries = int64(entries)
	s.cache.Delete(identifier)
	s.notify()

	return result, nil
}
