package unit

import (
	"bytes"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/generative/mark/request"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"log/slog"
	"testing"
)

func TestToolCallLogsItsNameWithoutArguments(t *testing.T) {
	b := &bytes.Buffer{}
	h := &server.Hooks{}
	request.Hooks(h, slog.New(slog.NewJSONHandler(b, nil)), false)
	q := &mcp.CallToolRequest{}
	q.Method = string(mcp.MethodToolsCall)
	q.Params.Name = "golf"
	q.Params.Arguments = map[string]any{"password": "kilo"}
	h.OnBeforeAny[0](t.Context(), 1, mcp.MethodToolsCall, q)
	assert.StringContains(t, "tools/call golf", b.String())
	assert.StringNotContains(t, "kilo", b.String())
}

func TestVerboseToolCallLogsItsArguments(t *testing.T) {
	b := &bytes.Buffer{}
	h := &server.Hooks{}
	request.Hooks(h, slog.New(slog.NewJSONHandler(b, nil)), true)
	q := &mcp.CallToolRequest{}
	q.Method = string(mcp.MethodToolsCall)
	q.Params.Name = "golf"
	q.Params.Arguments = map[string]any{"password": "kilo"}
	h.OnBeforeAny[0](t.Context(), 1, mcp.MethodToolsCall, q)
	assert.StringContains(t, "kilo", b.String())
}
