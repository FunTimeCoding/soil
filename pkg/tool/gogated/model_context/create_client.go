package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model_context/argument"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/credential"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/register_client"
	"github.com/mark3labs/mcp-go/mcp"
	"strings"
)

func (s *Server) createClient(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.CreateClient,
) (*mcp.CallToolResult, error) {
	r := register_client.NewFleetRequest(
		a.Name,
		strings.Fields(a.RedirectLocator),
		strings.Fields(a.Audience),
		strings.Fields(a.Scope),
	)

	if a.Public {
		r.WithPublic()
	}

	result, e := s.service.RegisterClient(x, r)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(
		credential.New(result.ClientIdentifier, result.ClientSecret),
	)
}
