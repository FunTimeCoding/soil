package unit

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/tool_call"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/service_tester"
	"testing"
	"time"
)

func TestToolCallsBeyondOneInsertAreAllSaved(t *testing.T) {
	s := service_tester.New(t)
	s.Store.EnsureSession("large-session")
	calls := make([]*tool_call.Call, 0, 6000)

	for i := range 6000 {
		calls = append(
			calls,
			tool_call.New(
				"large-session",
				fmt.Sprintf("call-%d", i),
				"Bash",
				"{}",
				false,
				time.Date(2026, 5, 26, 11, 0, 0, 0, time.UTC),
			),
		)
	}

	assert.NoError(t, s.Store.Store.SaveToolCalls(t.Context(), calls))
	saved, e := s.Transcript.ToolCallsMatching(t.Context(), "Bash", time.Time{})
	assert.NoError(t, e)
	assert.Count(t, 6000, saved)
}
