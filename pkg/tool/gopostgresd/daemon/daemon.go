package daemon

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context/selection"
	"github.com/funtimecoding/soil/pkg/inventory/instance_client"
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/postgres/face"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/server"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/service/backup"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/service/catalog"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/service/query"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/types/postgres_instance"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/web"
)

type Daemon struct {
	inventory    *postgres_instance.Inventory
	pool         *pool.Pool[postgres_instance.Instance, *postgres_instance.Instance, *instance_client.Client[face.PostgresClient]]
	selection    *selection.Selection
	catalog      *catalog.Service
	query        *query.Service
	backup       *backup.Service
	pruner       *operation_clock.Clock
	modelContext *model_context.Server
	web          *web.Server
	server       *server.Server
}
