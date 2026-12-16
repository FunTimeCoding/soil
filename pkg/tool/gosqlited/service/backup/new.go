package backup

import (
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/relational/backup"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/face"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/inventory/instance"
	"time"
)

func New(
	i *instance.Inventory,
	p *pool.Pool[instance.Instance, *instance.Instance, face.Connection],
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
