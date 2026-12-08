package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/provision/model_context"
	"github.com/funtimecoding/soil/pkg/provision/types/update"
	"github.com/mark3labs/mcp-go/mcp"
	"testing"
)

func TestQueuedSyncIsAnsweredQuietly(t *testing.T) {
	m := memory.New()
	r, e := model_context.SyncResponse(
		t.Context(),
		m,
		nil,
		conflict.Format("sync already queued"),
	)
	assert.FatalOnError(t, e)
	assert.String(t, "sync already queued", r.Content[0].(mcp.TextContent).Text)
	assert.Count(t, 0, m.Events())
}

func TestUnexpectedSyncErrorIsCaptured(t *testing.T) {
	m := memory.New()
	_, e := model_context.SyncResponse(
		t.Context(),
		m,
		nil,
		errors.New("channel closed"),
	)
	assert.FatalOnError(t, e)
	assert.Count(t, 1, m.Events())
}

func TestFailedSyncIsNotCapturedTwice(t *testing.T) {
	m := memory.New()
	result := update.NewResult()
	result.Error = errors.New("sync failed")
	r, e := model_context.SyncResponse(t.Context(), m, result, nil)
	assert.FatalOnError(t, e)
	assert.String(t, "sync failed", r.Content[0].(mcp.TextContent).Text)
	assert.Count(t, 0, m.Events())
}
