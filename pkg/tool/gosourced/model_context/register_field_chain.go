package model_context

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) registerFieldChain() {
	s.server.AddTool(
		mcp.NewTool(
			constant.ChainFieldReads,
			mcp.WithDescription(
				"Chain a method call onto every read of a struct field in the module, e.g. s.database becomes s.database.WithContext(x). The method must return the field's own type, so every read stays valid where it sits. Each read resolves the arguments in its own scope and refuses where one does not resolve or does not fit. Writes are left alone, a read already followed by the method is skipped, and a read whose address is taken refuses. All-or-nothing.",
			),
			mcp.WithString(
				"package_path",
				mcp.Required(),
				mcp.Description(
					"Full import path of the package declaring the type.",
				),
			),
			mcp.WithString(
				constant.ParameterType,
				mcp.Required(),
				mcp.Description("Struct type holding the field, e.g. Store."),
			),
			mcp.WithString(
				"field",
				mcp.Required(),
				mcp.Description(
					"Field whose reads gain the call, e.g. database.",
				),
			),
			mcp.WithString(
				constant.SymbolMethod,
				mcp.Required(),
				mcp.Description(
					"Method chained onto each read, e.g. WithContext.",
				),
			),
			mcp.WithArray(
				"arguments",
				mcp.Items(map[string]any{"type": "string"}),
				mcp.Description(
					"Go expressions passed to the method at each read, resolved in that read's scope, e.g. x.",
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
				"dry_run",
				mcp.Description(
					"Report what the call would change without writing anything. Emits the same lines a real run does.",
				),
			),
		),
		mcp.NewTypedToolHandler(s.chainFieldReads),
	)
}
