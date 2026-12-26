package model_context

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) register() {
	s.server.AddTool(
		mcp.NewTool(
			constant.ListHosts,
			mcp.WithDescription(
				"List the devices and virtual machines the atlas has seen anything on, with how many workloads each carries",
			),
		),
		mcp.NewTypedToolHandler(s.ListHosts),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.ListWorkloads,
			mcp.WithDescription(
				"List what runs where: each service or process, the device or virtual machine it runs on, the source that saw it and when",
			),
			mcp.WithString(
				constant.HostArgument,
				mcp.Description(
					"Only what runs on this device or virtual machine",
				),
			),
			mcp.WithString(
				constant.SourceArgument,
				mcp.Description(
					"Only what this source saw, such as kubernetes or goprocessd",
				),
			),
			mcp.WithString(
				constant.PackageArgument,
				mcp.Description("Only workloads carrying this package"),
			),
		),
		mcp.NewTypedToolHandler(s.ListWorkloads),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.ListLeases,
			mcp.WithDescription(
				"List the DHCP leases seen on the network through the firewall, each with the host it resolves to; an unclaimed lease is one no inventory object holds",
			),
			mcp.WithString(
				constant.HostArgument,
				mcp.Description(
					"Only the hosts resolved to this device or virtual machine",
				),
			),
			mcp.WithBoolean(
				constant.UnclaimedArgument,
				mcp.Description("Only the hosts no inventory object holds"),
			),
		),
		mcp.NewTypedToolHandler(s.ListLeases),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.ListPowerStates,
			mcp.WithDescription(
				"List the power state each host last announced - asleep, awake or in a dark wake - and since when",
			),
		),
		mcp.NewTypedToolHandler(s.ListPowerStates),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.ListCertificateEndpoints,
			mcp.WithDescription(
				"List every name and port that presents a certificate, as the gateways' listeners declare them, each with the cert-manager certificate it should present; a wildcard listener is listed under one name routed through it",
			),
		),
		mcp.NewTypedToolHandler(s.ListCertificateEndpoints),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.ListDependencies,
			mcp.WithDescription(
				"List each daemon's peers: the target it dials, the device or virtual machine that target resolves to, and whether that host rests - asleep or not active in NetBox - so the peer's absence is expected. With a host, what loses a peer while that machine is down",
			),
			mcp.WithString(
				constant.HostArgument,
				mcp.Description(
					"Only the peers dialed at this device or virtual machine",
				),
			),
		),
		mcp.NewTypedToolHandler(s.ListDependencies),
	)
}
