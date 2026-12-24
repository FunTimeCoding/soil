package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) changeLabel(
	x context.Context,
	sessionIdentifier string,
	name string,
	target string,
	key string,
	q mcp.CallToolRequest,
) (string, error) {
	if v := q.GetString(constant.LabelAdd, ""); v != "" {
		return s.label.AddLabel(x, sessionIdentifier, name, target, key, v)
	}

	if v := q.GetString(constant.LabelRemove, ""); v != "" {
		return s.label.RemoveLabel(x, sessionIdentifier, name, target, key, v)
	}

	return s.label.SetLabel(
		x,
		sessionIdentifier,
		name,
		target,
		key,
		q.GetString(constant.Value, ""),
	)
}
