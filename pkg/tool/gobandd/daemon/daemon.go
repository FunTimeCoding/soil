package daemon

import (
	bandFace "github.com/funtimecoding/soil/pkg/band/face"
	"github.com/funtimecoding/soil/pkg/generative/model_context/selection"
	"github.com/funtimecoding/soil/pkg/inventory/instance_client"
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/inventory/instance"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/server"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/service"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/face"
)

type Daemon struct {
	inventory    *instance.Inventory
	pool         *pool.Pool[instance.Instance, *instance.Instance, *instance_client.Client[bandFace.BandClient]]
	selection    *selection.Selection
	netbox       face.Client
	netboxGuard  *peer.Guard
	promoter     *operation_clock.Clock
	service      *service.Service
	modelContext *model_context.Server
	server       *server.Server
}
