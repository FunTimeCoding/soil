package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system"
)

func (s *Service) raidLogs(
	x context.Context,
	identifier uint,
) ([]string, bool, error) {
	fights, e := s.store.RaidFights(x, int(identifier))

	if e != nil {
		return nil, false, e
	}

	var names []string

	for _, f := range fights {
		names = append(names, f.Filename)
	}

	for _, p := range s.EliteFiles(names) {
		if !system.FileExists(p) {
			return names, false, nil
		}
	}

	return names, len(names) > 0, nil
}
