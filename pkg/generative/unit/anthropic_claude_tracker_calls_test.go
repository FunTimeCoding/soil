package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/generative/anthropic/claude/tracker"
	"github.com/funtimecoding/soil/pkg/system/writer"
	"os"
	"path/filepath"
	"testing"
)

func TestFollowedCallsCarryFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session.jsonl")
	f, e := os.Create(path)
	assert.NoError(t, e)

	for _, line := range []string{
		`{"type":"assistant","timestamp":"2026-05-26T11:00:00.000Z","message":{"role":"assistant","content":[{"type":"tool_use","id":"alfa","name":"Bash","input":{"command":"ls"}},{"type":"tool_use","id":"bravo","name":"Bash","input":{"command":"false"}},{"type":"tool_use","id":"charlie","name":"Edit","input":{"file_path":"a.go"}}]}}`,
		`{"type":"user","timestamp":"2026-05-26T11:00:01.000Z","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"alfa","content":"a.go"},{"type":"tool_result","tool_use_id":"bravo","content":"exit 1","is_error":true},{"type":"tool_result","tool_use_id":"charlie","content":"ok"}]}}`,
	} {
		writer.Print(f, "%s\n", line)
	}

	errors.PanicClose(f)
	calls, g := tracker.Read(path, tracker.New(), []string{"Bash"})
	assert.NoError(t, g)
	assert.Count(t, 2, calls)
	assert.String(t, "alfa", calls[0].Identifier)
	assert.False(t, calls[0].Failed)
	assert.String(t, `{"command":"ls"}`, calls[0].Input)
	assert.String(t, "bravo", calls[1].Identifier)
	assert.True(t, calls[1].Failed)
}
