package service

import "github.com/funtimecoding/soil/pkg/tool/goproxmoxd/types/proxmox_instance"

func (s *Service) index(name string) int {
	return proxmox_instance.Index(s.inventory, name)
}
