package probe_tool

import (
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/network/constant"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func (s *Tool) Register(m *server.MCPServer) {
	m.AddTool(
		mcp.NewTool(
			constant.ResolveTool,
			mcp.WithDescription(
				"Resolve a name from this host, as dig does: its records of one kind, from the system resolver or a named server",
			),
			mcp.WithString(
				generativeConstant.ParameterName,
				mcp.Required(),
				mcp.Description("The name to resolve, or an address for PTR"),
			),
			mcp.WithString(
				constant.KindParameter,
				mcp.Description(
					"A, AAAA, CNAME, TXT, MX, NS, SRV or PTR (default: A)",
				),
			),
			mcp.WithString(
				constant.ServerParameter,
				mcp.Description(
					"A resolver's address, port 53 unless given (default: the system resolver)",
				),
			),
		),
		mcp.NewTypedToolHandler(s.Resolve),
	)
	m.AddTool(
		mcp.NewTool(
			constant.PingTool,
			mcp.WithDescription(
				"Ping a host from this host: echoes sent and answered, with each round trip in milliseconds",
			),
			mcp.WithString(
				constant.HostParameter,
				mcp.Required(),
				mcp.Description("A name or an address"),
			),
			mcp.WithNumber(
				constant.CountParameter,
				mcp.Description("Echoes to send, 1 to 10 (default: 3)"),
			),
		),
		mcp.NewTypedToolHandler(s.Ping),
	)
	m.AddTool(
		mcp.NewTool(
			constant.ConnectTool,
			mcp.WithDescription(
				"Open a TCP connection from this host and close it: open, refused, timeout or unreachable, and how long it took",
			),
			mcp.WithString(
				constant.HostParameter,
				mcp.Required(),
				mcp.Description("A name or an address"),
			),
			mcp.WithNumber(
				constant.PortParameter,
				mcp.Required(),
				mcp.Description("The TCP port"),
			),
		),
		mcp.NewTypedToolHandler(s.Connect),
	)
	m.AddTool(
		mcp.NewTool(
			constant.RouteTool,
			mcp.WithDescription(
				"Show how this host reaches a destination: the source address, the interface, and the gateway where one is in the way",
			),
			mcp.WithString(
				constant.DestinationParameter,
				mcp.Required(),
				mcp.Description("A name or an address"),
			),
		),
		mcp.NewTypedToolHandler(s.Route),
	)
}
