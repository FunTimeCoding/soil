package history_tool

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/reader"
	"github.com/mark3labs/mcp-go/server"
)

func Register(
	m *server.MCPServer,
	h *reader.Reader,
	r face.Reporter,
) {
	s := &Server{server: m, reader: h, reporter: r}
	s.registerHistory()
}
