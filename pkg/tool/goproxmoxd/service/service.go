package service

import (
	"github.com/funtimecoding/soil/pkg/event/notifier"
	soilFace "github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/inventory/instance_client"
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/proxmox/face"
	ssh "github.com/funtimecoding/soil/pkg/ssh/face"
	netbox "github.com/funtimecoding/soil/pkg/tool/gonetboxd/face"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/types/floor"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/types/proxmox_instance"
	"sync"
)

type Service struct {
	inventory   *proxmox_instance.Inventory
	pool        *pool.Pool[proxmox_instance.Instance, *proxmox_instance.Instance, *instance_client.Client[face.ProxmoxClient]]
	shells      *pool.Pool[proxmox_instance.Instance, *proxmox_instance.Instance, ssh.SSHClient]
	netbox      netbox.Client
	netboxGuard *peer.Guard
	logger      *logger.Logger
	reporter    soilFace.Reporter
	notifier    *notifier.Notifier
	mutex       sync.RWMutex
	floor       *floor.Floor
}
