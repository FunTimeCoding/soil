package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model_context/argument"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) discardAuthorityRequest(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.AuthorityRequestName,
) (*mcp.CallToolResult, error) {
	if e := s.service.DiscardAuthorityRequest(x, a.Name); e != nil {
		return s.answer(x, e)
	}

	return response.Success("request for %s discarded", a.Name)
}
