package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/model_context/argument"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/types/service_creation"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) CreateService(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.ServiceCreation,
) (*mcp.CallToolResult, error) {
	if a.Name == "" || a.Protocol == "" || len(a.Ports) == 0 {
		return response.Fail("name, protocol and ports are required")
	}

	c := service_creation.New()
	c.Device = a.Device
	c.VirtualMachine = a.VirtualMachine
	c.Name = a.Name
	c.Protocol = a.Protocol
	c.Ports = ports(a.Ports)
	c.Addresses = a.Addresses
	c.Description = a.Description
	c.DomainNameOverride = a.DomainNameOverride
	result, e := s.service.CreateService(x, c)

	if e != nil {
		return s.answerMessage(x, e, "service not created")
	}

	return response.SuccessAny(convert.Service(result))
}
