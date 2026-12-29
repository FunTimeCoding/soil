package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/model_context/argument"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/addition"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/package_scope"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) addParameters(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.AddParameters,
) (*mcp.CallToolResult, error) {
	if len(a.Functions) == 0 {
		return response.Fail("functions is required")
	}

	var additions []*addition.Parameter

	for _, f := range a.Functions {
		p := addition.NewParameter(
			f.PackagePath,
			f.Name,
			f.Receiver,
			f.Parameter,
			f.Type,
			f.Position,
			f.Argument,
		).WithAlternatives(f.Alternatives...)

		if e := p.Validate(); e != nil {
			return response.Fail("%s", e)
		}

		additions = append(additions, p)
	}

	directory, e := s.resolveDirectory(x)

	if e != nil {
		return s.answer(x, e)
	}

	if len(a.Scope) > 0 && !a.Propagate {
		return response.Fail("scope limits propagate; pass propagate too")
	}

	var r *output.Results

	if a.Propagate {
		r, e = s.symbol.PropagateParameters(
			turnContext(x),
			directory,
			additions,
			a.Imports,
			package_scope.New(a.Scope...),
			a.DryRun,
		)
	} else {
		r, e = s.symbol.AddParameters(
			turnContext(x),
			directory,
			additions,
			a.Imports,
			a.DryRun,
		)
	}

	if e != nil {
		return s.answer(x, e)
	}

	return answerConcerns(r)
}
