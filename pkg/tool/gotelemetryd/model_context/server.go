package model_context

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/service/issue"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/service/usage"
	"github.com/mark3labs/mcp-go/server"
)

type Server struct {
	server   *server.MCPServer
	usage    *usage.Service
	issue    *issue.Service
	reporter face.Reporter
	logger   *logger.Logger
}
