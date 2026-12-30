package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/convert"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) requestAuthority(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.RequestAuthority,
) (*mcp.CallToolResult, error) {
	b := &server.AuthorityRequestBody{
		Name:            a.Name,
		PermittedDomain: a.PermittedDomain,
	}
	optionalText(&b.Request, a.Request)
	optionalText(&b.CommonName, a.CommonName)
	optionalSlice(&b.PermittedAddress, a.PermittedAddress)

	if len(a.PermittedKind) > 0 {
		b.PermittedKind = new(convert.TextLeafKind(a.PermittedKind))
	}

	optionalNumber(&b.ValidYear, a.ValidYear)
	result, e := s.service.RequestAuthority(x, b)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(convert.AuthorityRequest(result))
}
