package backup_web

import (
	"context"
	"github.com/funtimecoding/soil/pkg/relational/types/backup_summary"
)

func (s *Server) summary(
	x context.Context,
	instance string,
) (*backup_summary.Summary, error) {
	size, e := s.backups.StoreSize(x, instance)

	if e != nil {
		return nil, e
	}

	v, f := s.backups.List(instance)

	if f != nil {
		return nil, f
	}

	return backup_summary.New(instance, size, v), nil
}
