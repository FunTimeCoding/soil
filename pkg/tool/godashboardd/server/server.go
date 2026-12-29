package server

import (
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/service/concern_overview"
	"net/http"
)

type Server struct {
	overview      *concern_overview.Service
	interfaceTree http.Handler
}
