package server

import (
	"github.com/mark3labs/mcp-go/server"
	"log/slog"
	"net/url"
)

type Server struct {
	server             *server.MCPServer
	logger             *slog.Logger
	openAuthentication bool
	resource           *url.URL
	issuer             string
}
