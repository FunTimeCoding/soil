package model_context

import (
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) registerError() {
	s.server.AddTool(
		mcp.NewTool(
			constant.ListErrorIssues,
			mcp.WithDescription(
				"List the open error issues the services reported, the last seen first. An issue groups every occurrence of one error.",
			),
		),
		mcp.NewTypedToolHandler(s.listErrorIssues),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.GetErrorIssue,
			mcp.WithDescription(
				"Get one error issue with its latest occurrence: exceptions, stack and contexts.",
			),
			mcp.WithNumber(
				generativeConstant.ParameterIdentifier,
				mcp.Description("Identifier from list_error_issues."),
				mcp.Required(),
			),
		),
		mcp.NewTypedToolHandler(s.getErrorIssue),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.DeleteErrorIssue,
			mcp.WithDescription(
				"Delete an error issue once it is resolved. If the error comes back, it is a new issue.",
			),
			mcp.WithNumber(
				generativeConstant.ParameterIdentifier,
				mcp.Description("Identifier from list_error_issues."),
				mcp.Required(),
			),
		),
		mcp.NewTypedToolHandler(s.deleteErrorIssue),
	)
}
