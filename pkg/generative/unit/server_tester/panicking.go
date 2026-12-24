package server_tester

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/generative/mark/server"
	"github.com/funtimecoding/soil/pkg/identity"
	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/mcp"
)

func (o *Tester) Panicking(r face.Reporter) *client.Client {
	o.t.Helper()
	s := server.New(identity.Example(), r).WithResources().Server()
	s.AddTool(
		mcp.NewTool("golf"),
		func(
			context.Context,
			mcp.CallToolRequest,
		) (*mcp.CallToolResult, error) {
			panic(constant.FixtureToolPanic)
		},
	)
	s.AddResource(
		mcp.NewResource("test://charlie", constant.FixturePanickingResource),
		func(
			context.Context,
			mcp.ReadResourceRequest,
		) ([]mcp.ResourceContents, error) {
			panic(constant.FixtureResourcePanic)
		},
	)

	return o.client(s)
}
