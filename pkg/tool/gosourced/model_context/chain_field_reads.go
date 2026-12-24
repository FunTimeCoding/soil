package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/model_context/argument"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/field_chain"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) chainFieldReads(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.ChainFieldReads,
) (*mcp.CallToolResult, error) {
	if a.PackagePath == "" || a.Type == "" || a.Field == "" || a.Method == "" {
		return response.Fail(
			"package_path, type, field and method are required",
		)
	}

	directory, e := s.resolveDirectory(x)

	if e != nil {
		return s.answer(x, e)
	}

	r, e := s.symbol.ChainFieldReads(
		turnContext(x),
		directory,
		field_chain.NewRequest(
			a.PackagePath,
			a.Type,
			a.Field,
			a.Method,
			a.Arguments,
			a.Imports,
		),
		a.DryRun,
	)

	if e != nil {
		return s.answer(x, e)
	}

	return answerConcerns(r)
}
