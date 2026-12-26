package daemon

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context/selection"
	"github.com/funtimecoding/soil/pkg/inventory/instance_client"
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/peer"
	proxmoxFace "github.com/funtimecoding/soil/pkg/proxmox/face"
	ssh "github.com/funtimecoding/soil/pkg/ssh/face"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/face"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/server"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/service"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/types/proxmox_instance"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/web"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/worker/hypervisor_observer"
)

type Daemon struct {
	inventory    *proxmox_instance.Inventory
	pool         *pool.Pool[proxmox_instance.Instance, *proxmox_instance.Instance, *instance_client.Client[proxmoxFace.ProxmoxClient]]
	shells       *pool.Pool[proxmox_instance.Instance, *proxmox_instance.Instance, ssh.SSHClient]
	selection    *selection.Selection
	netbox       face.Client
	netboxGuard  *peer.Guard
	service      *service.Service
	modelContext *model_context.Server
	observer     *hypervisor_observer.Observer
	reconcile    *operation_clock.Clock
	web          *web.Server
	server       *server.Server
}
