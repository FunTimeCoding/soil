package seed_tracker

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/discovered_file"
)

func (s *Service) Sync(
	x context.Context,
	files []discovered_file.File,
) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	var paths []string

	for _, f := range files {
		paths = append(paths, f.Path)

		if e := s.store.UpsertSeed(
			x,
			f.Name,
			f.Path,
			f.ContentHash,
			f.Content,
			f.ModifyTime,
		); e != nil {
			return e
		}
	}

	if e := s.store.RemoveMissing(x, paths); e != nil {
		return e
	}

	if e := s.store.Compact(x); e != nil {
		return e
	}

	s.notifier.NotifyDebounced()

	return nil
}
