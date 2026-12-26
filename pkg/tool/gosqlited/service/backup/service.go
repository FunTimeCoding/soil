package backup

import (
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/relational/backup"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/face"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/types/sqlite_instance"
	"time"
)

type Service struct {
	inventory *sqlite_instance.Inventory
	pool      *pool.Pool[sqlite_instance.Instance, *sqlite_instance.Instance, face.Connection]
	store     *backup.Store
	holders   face.Holders
	clock     func() time.Time
	logger    *logger.Logger
}
