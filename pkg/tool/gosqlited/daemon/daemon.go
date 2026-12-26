package daemon

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context/selection"
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/face"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/server"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/service/backup"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/service/catalog"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/service/query"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/types/sqlite_instance"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/web"
)

type Daemon struct {
	inventory    *sqlite_instance.Inventory
	pool         *pool.Pool[sqlite_instance.Instance, *sqlite_instance.Instance, face.Connection]
	selection    *selection.Selection
	catalog      *catalog.Service
	query        *query.Service
	backup       *backup.Service
	pruner       *operation_clock.Clock
	modelContext *model_context.Server
	web          *web.Server
	server       *server.Server
}
