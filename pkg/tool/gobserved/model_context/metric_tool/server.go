package metric_tool

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/inventory/instance_tool"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/metric"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance"
	"github.com/mark3labs/mcp-go/server"
)

type Server struct {
	server    *server.MCPServer
	service   *metric.Service
	instances *instance_tool.Tool[observability_instance.Instance, *observability_instance.Instance]
	reporter  face.Reporter
}
