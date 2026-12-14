package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/generative/unit/server_tester"
	"github.com/funtimecoding/soil/pkg/telemetry/mock_recorder"
	"github.com/mark3labs/mcp-go/mcp"
	"testing"
)

func TestToolCallRecordedOnModelContextSurface(t *testing.T) {
	r := mock_recorder.New()
	q := mcp.CallToolRequest{}
	q.Params.Name = "golf"
	_, e := server_tester.New(t).Recording(r).CallTool(t.Context(), q)
	assert.FatalOnError(t, e)
	records := r.Records()
	assert.Count(t, 1, records)
	assert.String(t, "golf", records[0].Tool)
	assert.String(t, "model_context", records[0].Surface)
	assert.String(t, "success", records[0].Outcome)
}
