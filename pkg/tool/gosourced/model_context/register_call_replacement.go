package model_context

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) registerCallReplacement() {
	s.server.AddTool(
		mcp.NewTool(
			constant.ReplaceCalls,
			mcp.WithDescription(
				"Replace every call of a function in the module with the first of the given expressions that resolves at the call and fits its result, e.g. context.Background() becomes t.Context() inside a test. Each call tries the alternatives in order in its own scope; a call where none resolves refuses with the reasons. All-or-nothing unless partial, which replaces what resolves and lists the rest as hand work.",
			),
			mcp.WithString(
				"package_path",
				mcp.Required(),
				mcp.Description(
					"Full import path of the package declaring the function. Imported packages work too, e.g. context.",
				),
			),
			mcp.WithString(
				"symbol",
				mcp.Required(),
				mcp.Description(
					"Function whose calls are replaced, e.g. Background.",
				),
			),
			mcp.WithArray(
				"alternatives",
				mcp.Required(),
				mcp.Items(map[string]any{"type": "string"}),
				mcp.Description(
					"Go expressions tried in order at each call, the first that resolves there and fits the call's result replacing it, e.g. t.Context() then o.t.Context().",
				),
			),
			mcp.WithArray(
				"scope",
				mcp.Items(map[string]any{"type": "string"}),
				mcp.Description(
					"Package patterns searched, e.g. ./pkg/peer/...; the whole module when empty.",
				),
			),
			mcp.WithArray(
				"imports",
				mcp.Items(map[string]any{"type": "string"}),
				mcp.Description(
					"Import paths for package qualifiers that are ambiguous or not yet in the build graph.",
				),
			),
			mcp.WithBoolean(
				"partial",
				mcp.Description(
					"Replace the calls that resolve even when others do not; those are listed as hand work.",
				),
			),
			mcp.WithBoolean(
				"dry_run",
				mcp.Description(
					"Report what the call would change without writing anything. Emits the same lines a real run does.",
				),
			),
		),
		mcp.NewTypedToolHandler(s.replaceCalls),
	)
}
