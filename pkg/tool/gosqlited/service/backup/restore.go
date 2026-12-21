package backup

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/external/sqlite_file"
)

func (s *Service) Restore(
	x context.Context,
	instance string,
	name string,
) (string, error) {
	i, e := s.find(instance)

	if e != nil {
		return "", e
	}

	path, f := s.store.Existing(instance, name)

	if f != nil {
		return "", f
	}

	if g := s.store.Verify(path); g != nil {
		return "", g
	}

	wal, h := s.release(x, instance)

	if h != nil {
		return "", h
	}

	if j := s.refuseHeld(x, i.Path); j != nil {
		return "", j
	}

	if k := sqlite_file.Stage(path, i.Path, wal); k != nil {
		return "", k
	}

	return i.Path, nil
}
