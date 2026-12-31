package server

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/service/usage"
	"net/http"
)

type Server struct {
	usage         *usage.Service
	reporter      face.Reporter
	interfaceTree http.Handler
}
