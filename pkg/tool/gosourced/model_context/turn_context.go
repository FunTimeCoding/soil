package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/turn_scheduler"
	"github.com/mark3labs/mcp-go/server"
)

func turnContext(x context.Context) context.Context {
	if c := server.ClientSessionFromContext(x); c != nil {
		return turn_scheduler.WithSession(x, c.SessionID())
	}

	return x
}
