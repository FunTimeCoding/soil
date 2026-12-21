package backup

import (
	"context"
	"github.com/funtimecoding/soil/pkg/relational/types/backup"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/external/sqlite_file"
	"time"
)

func (s *Service) written(
	x context.Context,
	instance string,
	path string,
) (*backup.Backup, error) {
	c, e := s.pool.Client(instance)

	if e != nil {
		return nil, e
	}

	if f := c.Snapshot(x, path); f != nil {
		return nil, f
	}

	tables, g := sqlite_file.Check(x, path)

	if g != nil {
		return nil, g
	}

	sum, size, h := s.store.WriteChecksum(path)

	if h != nil {
		return nil, h
	}

	result := backup.New(instance, "", time.Time{}, size)
	result.Checksum = sum
	result.Tables = tables

	return result, nil
}
