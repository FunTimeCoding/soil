package backup

import (
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/relational/backup"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/face"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/inventory/instance"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/peered"
	"time"
)

func New(
	i *instance.Inventory,
	p *pool.Pool[instance.Instance, *instance.Instance, *peered.Peered],
	s *backup.Store,
	d face.Dump,
	clock func() time.Time,
	l *logger.Logger,
) *Service {
	return &Service{
		inventory: i,
		pool:      p,
		store:     s,
		dump:      d,
		clock:     clock,
		logger:    l,
	}
}
