package model_context

import (
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) registerServices() {
	override := mcp.WithString(
		constant.DomainNameOverride,
		mcp.Description(
			"The name clients reach it by, where that differs from its addresses' DNS name; empty clears it",
		),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.ListServices,
			mcp.WithDescription(
				"List NetBox services - what listens on which ports of a device or virtual machine - every one, or one parent's",
			),
			mcp.WithString(
				constant.Device,
				mcp.Description("Only this device's services"),
			),
			mcp.WithString(
				constant.VirtualMachine,
				mcp.Description("Only this virtual machine's services"),
			),
		),
		mcp.NewTypedToolHandler(s.ListServices),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.CreateService,
			mcp.WithDescription(
				"Record a service on exactly one of a device and a virtual machine",
			),
			mcp.WithString(
				generativeConstant.ParameterName,
				mcp.Required(),
				mcp.Description("Service name, e.g. http or ssh"),
			),
			mcp.WithString(
				constant.Device,
				mcp.Description("Device it runs on"),
			),
			mcp.WithString(
				constant.VirtualMachine,
				mcp.Description("Virtual machine it runs on"),
			),
			mcp.WithString(
				constant.Protocol,
				mcp.Required(),
				mcp.Description("tcp, udp or sctp"),
			),
			mcp.WithArray(
				constant.Ports,
				mcp.Required(),
				mcp.WithNumberItems(),
				mcp.Description("Ports it listens on"),
			),
			mcp.WithArray(
				constant.Addresses,
				mcp.WithStringItems(),
				mcp.Description(
					"Addresses it listens on, each one its parent holds",
				),
			),
			mcp.WithString(
				constant.Description,
				mcp.Description("Service description"),
			),
			override,
		),
		mcp.NewTypedToolHandler(s.CreateService),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.UpdateService,
			mcp.WithDescription(
				"Change a service; what is left out stays, a list given replaces the whole list",
			),
			mcp.WithNumber(
				generativeConstant.ParameterIdentifier,
				mcp.Required(),
				mcp.Description("Service identifier"),
			),
			mcp.WithString(
				generativeConstant.ParameterName,
				mcp.Description("New service name"),
			),
			mcp.WithString(
				constant.Protocol,
				mcp.Description("tcp, udp or sctp"),
			),
			mcp.WithArray(
				constant.Ports,
				mcp.WithNumberItems(),
				mcp.Description("Ports it listens on"),
			),
			mcp.WithArray(
				constant.Addresses,
				mcp.WithStringItems(),
				mcp.Description(
					"Addresses it listens on, each one its parent holds",
				),
			),
			mcp.WithString(
				constant.Description,
				mcp.Description("Service description"),
			),
			override,
		),
		mcp.NewTypedToolHandler(s.UpdateService),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.DeleteService,
			mcp.WithDescription("Delete a service"),
			mcp.WithNumber(
				generativeConstant.ParameterIdentifier,
				mcp.Required(),
				mcp.Description("Service identifier"),
			),
		),
		mcp.NewTypedToolHandler(s.DeleteService),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.UpdateAddress,
			mcp.WithDescription(
				"Change an IP address's DNS name, status or description",
			),
			mcp.WithNumber(
				generativeConstant.ParameterIdentifier,
				mcp.Required(),
				mcp.Description("IP address identifier"),
			),
			mcp.WithString(
				constant.DomainName,
				mcp.Description("The DNS name it answers to; empty clears it"),
			),
			mcp.WithString(
				constant.Status,
				mcp.Description("active, reserved, deprecated, dhcp or slaac"),
			),
			mcp.WithString(
				constant.Description,
				mcp.Description("Address description"),
			),
		),
		mcp.NewTypedToolHandler(s.UpdateAddress),
	)
}
