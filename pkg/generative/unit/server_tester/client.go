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
	assert.NoError(o.t, e)
	o.t.Cleanup(func() { assert.NoError(o.t, result.Close()) })
	assert.NoError(o.t, result.Start(o.t.Context()))
	_, f := result.Initialize(o.t.Context(), mcp.InitializeRequest{})
	assert.NoError(o.t, f)

	return result
}
