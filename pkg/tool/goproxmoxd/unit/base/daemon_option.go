package base

import (
	proxmox "github.com/funtimecoding/soil/pkg/proxmox/face"
	ssh "github.com/funtimecoding/soil/pkg/ssh/face"
	netbox "github.com/funtimecoding/soil/pkg/tool/gonetboxd/face"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/option"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/types/proxmox_instance"
)

func (s *Server) daemonOption() *option.Proxmox {
	result := option.New()
	result.Inventory = s.Inventory()
	result.Hypervisor = func(i *proxmox_instance.Instance) (proxmox.ProxmoxClient, error) {
		return s.Instance(i.Name).Hypervisor, nil
	}
	result.Shell = func(i *proxmox_instance.Instance) (ssh.SSHClient, error) {
		return s.Instance(i.Name).Shell, nil
	}

	if s.Netbox != nil {
		result.Netbox = func() netbox.Client { return s.Netbox }
	}

	return result
}
