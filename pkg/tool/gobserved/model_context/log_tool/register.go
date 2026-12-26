package log_tool

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/inventory/instance_tool"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/log"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/observability_instance"
	"github.com/mark3labs/mcp-go/server"
)

func Register(
	m *server.MCPServer,
	v *log.Service,
	i *instance_tool.Tool[observability_instance.Instance, *observability_instance.Instance],
	r face.Reporter,
) {
	s := &Server{server: m, service: v, instances: i, reporter: r}
	s.registerQueries()
	s.registerLabels()
}
