package backup

import (
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/relational/backup"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/face"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/types/sqlite_instance"
	"time"
)

func New(
	i *sqlite_instance.Inventory,
	p *pool.Pool[sqlite_instance.Instance, *sqlite_instance.Instance, face.Connection],
	s *backup.Store,
	h face.Holders,
	clock func() time.Time,
	l *logger.Logger,
) *Service {
	return &Service{
		inventory: i,
		pool:      p,
		store:     s,
		holders:   h,
		clock:     clock,
		logger:    l,
	}
}
