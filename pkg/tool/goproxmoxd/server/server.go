package server

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/service"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/types/proxmox_instance"
	"net/http"
)

type Server struct {
	service       *service.Service
	inventory     *proxmox_instance.Inventory
	reporter      face.Reporter
	interfaceTree http.Handler
}
