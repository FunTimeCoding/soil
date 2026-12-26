package backup

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/relational/types/backup"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/types/postgres_instance"
	"time"
)

func (s *Service) written(
	x context.Context,
	i *postgres_instance.Instance,
	guard *peer.Guard,
	path string,
) (*backup.Backup, error) {
	if e := guard.Attempt(
		x,
		func(y context.Context) error { return s.dump.Dump(y, i, path) },
	); e != nil {
		return nil, e
	}

	sum, size, f := s.store.WriteChecksum(path)

	if f != nil {
		return nil, f
	}

	tables, g := s.dump.Count(x, path)

	if g != nil {
		return nil, g
	}

	result := backup.New(i.Name, "", time.Time{}, size)
	result.Checksum = sum
	result.Tables = tables

	return result, nil
}
