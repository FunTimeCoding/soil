package model_context

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/inventory/instance_tool"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/dashboard_set"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance"
	"github.com/mark3labs/mcp-go/server"
)

type Server struct {
	server     *server.MCPServer
	dashboards *dashboard_set.Set
	instances  *instance_tool.Tool[instance.Instance, *instance.Instance]
	reporter   face.Reporter
	logger     *logger.Logger
}
