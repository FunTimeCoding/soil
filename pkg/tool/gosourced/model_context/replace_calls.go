package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/model_context/argument"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/call_replacement"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) replaceCalls(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.ReplaceCalls,
) (*mcp.CallToolResult, error) {
	if a.PackagePath == "" || a.Symbol == "" || len(a.Alternatives) == 0 {
		return response.Fail(
			"package_path, symbol and alternatives are required",
		)
	}

	directory, e := s.resolveDirectory(x)

	if e != nil {
		return s.answer(x, e)
	}

	r, e := s.symbol.ReplaceCalls(
		turnContext(x),
		directory,
		call_replacement.NewRequest(
			a.PackagePath,
			a.Symbol,
			a.Alternatives,
			a.Scope,
			a.Imports,
			a.Partial,
		),
		a.DryRun,
	)

	if e != nil {
		return s.answer(x, e)
	}

	return answerConcerns(r)
}
