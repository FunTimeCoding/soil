package option

import (
	proxmox "github.com/funtimecoding/soil/pkg/proxmox/face"
	ssh "github.com/funtimecoding/soil/pkg/ssh/face"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/face"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/types/proxmox_instance"
	"github.com/funtimecoding/soil/pkg/web/option"
)

type Proxmox struct {
	option.Web
	Metric     option.Web
	Inventory  *proxmox_instance.Inventory
	Hypervisor func(*proxmox_instance.Instance) (proxmox.ProxmoxClient, error)
	Shell      func(*proxmox_instance.Instance) (ssh.SSHClient, error)
	Netbox     func() face.Client
}
