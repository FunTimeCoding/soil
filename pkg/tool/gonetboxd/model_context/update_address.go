package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/netbox/address_change"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) UpdateAddress(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.AddressChange,
) (*mcp.CallToolResult, error) {
	if a.DomainName == nil && a.Status == nil && a.Description == nil {
		return response.Fail(
			"nothing to update: pass domain_name, status or description",
		)
	}

	d := address_change.New()
	d.DomainName = a.DomainName
	d.Status = a.Status
	d.Description = a.Description
	result, e := s.service.UpdateAddress(x, int64(a.Identifier), d)

	if e != nil {
		return s.answerMessage(x, e, "address not updated")
	}

	return response.SuccessAny(convert.Address(result))
}
