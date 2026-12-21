package model_context

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/service"
	"github.com/mark3labs/mcp-go/server"
)

type Server struct {
	server         *server.MCPServer
	service        *service.Service
	reporter       face.Reporter
	authentication bool
	logger         *logger.Logger
}
