package server_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func (o *Tester) client(s *server.MCPServer) *client.Client {
	o.t.Helper()
	o.t.Cleanup(func() { errors.PanicClose(s) })
	result, e := client.NewInProcessClient(s)
	assert.FatalOnError(o.t, e)
	o.t.Cleanup(func() { assert.FatalOnError(o.t, result.Close()) })
	assert.FatalOnError(o.t, result.Start(o.t.Context()))
	_, f := result.Initialize(o.t.Context(), mcp.InitializeRequest{})
	assert.FatalOnError(o.t, f)

	return result
}
