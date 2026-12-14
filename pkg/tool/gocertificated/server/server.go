package server

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/service"
	"net/http"
)

type Server struct {
	service       *service.Service
	reporter      face.Reporter
	interfaceTree http.Handler
}
