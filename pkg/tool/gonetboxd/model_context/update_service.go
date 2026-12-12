package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/model_context/argument"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/types/service_change"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) UpdateService(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.ServiceChange,
) (*mcp.CallToolResult, error) {
	c := service_change.New()
	c.Name = a.Name
	c.Protocol = a.Protocol
	c.Addresses = a.Addresses
	c.Description = a.Description
	c.DomainNameOverride = a.DomainNameOverride

	if a.Ports != nil {
		c.Ports = new(ports(*a.Ports))
	}

	result, e := s.service.UpdateService(x, int64(a.Identifier), c)

	if e != nil {
		return s.answerMessage(x, e, "service not updated")
	}

	return response.SuccessAny(convert.Service(result))
}
