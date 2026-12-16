package backup

import (
	"context"
	"errors"
	relationalConstant "github.com/funtimecoding/soil/pkg/relational/constant"
	"github.com/funtimecoding/soil/pkg/relational/types/backup"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/constant"
)

func (s *Service) Create(
	x context.Context,
	instance string,
) (*backup.Backup, error) {
	i, e := s.find(instance)

	if e != nil {
		return nil, e
	}

	p, c := s.pool.Client(instance)

	if c != nil {
		return nil, c
	}

	at := s.clock().UTC()
	name := at.Format(relationalConstant.BackupNameLayout)
	path, f := s.store.Prepare(instance, name)

	if f != nil {
		return nil, f
	}

	y, cancel := context.WithTimeout(x, constant.DumpTimeout)
	defer cancel()
	result, g := s.written(y, i, p.Guard(), path)

	if g != nil {
		return nil, errors.Join(g, s.store.Discard(path))
	}

	result.Name = name
	result.Time = at
	pruned, h := s.store.Prune(instance, at)

	if h != nil {
		s.logger.Plain("prune %s backups: %v", instance, h)
	}

	result.Pruned = pruned

	return result, nil
}
