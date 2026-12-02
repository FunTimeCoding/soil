package backup

import (
	"context"
	"errors"
	relationalConstant "github.com/funtimecoding/soil/pkg/relational/constant"
	"github.com/funtimecoding/soil/pkg/relational/types/backup"
)

func (s *Service) Create(
	x context.Context,
	instance string,
) (*backup.Backup, error) {
	if _, e := s.find(instance); e != nil {
		return nil, e
	}

	at := s.clock().UTC()
	name := at.Format(relationalConstant.BackupNameLayout)
	path, f := s.store.Prepare(instance, name)

	if f != nil {
		return nil, f
	}

	result, g := s.written(x, instance, path)

	if g != nil {
		return nil, errors.Join(g, s.store.Discard(path))
	}

	result.Name = name
	result.Time = at

	return result, nil
}
