package backup

import (
	"github.com/funtimecoding/soil/pkg/inventory/instance_client"
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/log/logger"
	postgresFace "github.com/funtimecoding/soil/pkg/postgres/face"
	"github.com/funtimecoding/soil/pkg/relational/backup"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/face"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/types/postgres_instance"
	"time"
)

func New(
	i *postgres_instance.Inventory,
	p *pool.Pool[postgres_instance.Instance, *postgres_instance.Instance, *instance_client.Client[postgresFace.PostgresClient]],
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
