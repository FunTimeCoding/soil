package server

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/service"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/types/band_instance"
	"net/http"
)

type Server struct {
	service       *service.Service
	inventory     *band_instance.Inventory
	reporter      face.Reporter
	interfaceTree http.Handler
}
