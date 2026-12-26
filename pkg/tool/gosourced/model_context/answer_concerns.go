package model_context

import (
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/convert"
	"github.com/mark3labs/mcp-go/mcp"
)

func answerConcerns(r *output.Results) (*mcp.CallToolResult, error) {
	if blocked := r.Blocked(); len(blocked) > 0 {
		return response.Fail("%s", convert.ConcernText(blocked))
	}

	return response.Success(convert.ConcernText(r.Entries))
}
