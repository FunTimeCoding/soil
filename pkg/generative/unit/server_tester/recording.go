package server_tester

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/generative/mark/server"
	"github.com/funtimecoding/soil/pkg/identity"
	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/mcp"
)

func (o *Tester) Recording(r face.Recorder) *client.Client {
	o.t.Helper()
	s := server.New(identity.Example(), memory.New()).WithRecorder(r).Server()
	s.AddTool(
		mcp.NewTool("golf"),
		func(
			context.Context,
			mcp.CallToolRequest,
		) (*mcp.CallToolResult, error) {
			return response.Success("hotel")
		},
	)

	return o.client(s)
}
