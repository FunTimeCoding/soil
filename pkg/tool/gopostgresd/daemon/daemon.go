package daemon

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context/selection"
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/inventory/instance"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/peered"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/server"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/service/backup"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/service/catalog"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/service/query"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/web"
	"github.com/funtimecoding/soil/pkg/worker"
)

type Daemon struct {
	inventory    *instance.Inventory
	pool         *pool.Pool[instance.Instance, *instance.Instance, *peered.Peered]
	selection    *selection.Selection
	catalog      *catalog.Service
	query        *query.Service
	backup       *backup.Service
	pruner       *worker.Worker
	modelContext *model_context.Server
	web          *web.Server
	server       *server.Server
}
