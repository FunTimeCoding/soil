package model_context

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) register() {
	s.server.AddTool(
		mcp.NewTool(
			constant.ListPlaces,
			mcp.WithDescription(
				"List the devices and virtual machines the atlas has seen anything on, with how many placements each carries",
			),
		),
		mcp.NewTypedToolHandler(s.ListPlaces),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.ListPlacements,
			mcp.WithDescription(
				"List what runs where: each service or process, the device or virtual machine it runs on, the source that saw it and when",
			),
			mcp.WithString(
				constant.PlaceArgument,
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
				mcp.Description("Only placements carrying this package"),
			),
		),
		mcp.NewTypedToolHandler(s.ListPlacements),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.ListSightings,
			mcp.WithDescription(
				"List the hosts seen on the network through the firewall's leases, each with the place it resolves to; an unclaimed host is one no inventory object holds",
			),
			mcp.WithString(
				constant.PlaceArgument,
				mcp.Description(
					"Only the hosts resolved to this device or virtual machine",
				),
			),
			mcp.WithBoolean(
				constant.UnclaimedArgument,
				mcp.Description("Only the hosts no inventory object holds"),
			),
		),
		mcp.NewTypedToolHandler(s.ListSightings),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.ListPresences,
			mcp.WithDescription(
				"List the presence each place last announced - asleep, awake or in a dark wake - and since when",
			),
		),
		mcp.NewTypedToolHandler(s.ListPresences),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.ListDependencies,
			mcp.WithDescription(
				"List each daemon's peers: the host it dials, the device or virtual machine that host resolves to, and whether that place rests - asleep or not active in NetBox - so the peer's absence is expected. With a place, what loses a peer while that machine is down",
			),
			mcp.WithString(
				constant.PlaceArgument,
				mcp.Description(
					"Only the peers dialed at this device or virtual machine",
				),
			),
		),
		mcp.NewTypedToolHandler(s.ListDependencies),
	)
}
