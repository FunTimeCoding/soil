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

type Service struct {
	inventory *postgres_instance.Inventory
	pool      *pool.Pool[postgres_instance.Instance, *postgres_instance.Instance, *instance_client.Client[postgresFace.PostgresClient]]
	store     *backup.Store
	dump      face.Dump
	clock     func() time.Time
	logger    *logger.Logger
}
