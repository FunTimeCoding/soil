package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/not_selected"
	"github.com/funtimecoding/soil/pkg/tool/goreach"
	"testing"
)

func TestTranscriptPathWithoutSessionIsNotSelected(t *testing.T) {
	_, e := goreach.TranscriptPath(t.Context(), "", nil, "", t.TempDir())
	assert.True(t, not_selected.Is(e))
}

func TestTranscriptPathWithoutTranscriptIsNotFound(t *testing.T) {
	_, e := goreach.TranscriptPath(
		t.Context(),
		"",
		nil,
		"alfa-bravo",
		t.TempDir(),
	)
	assert.True(t, not_found.Is(e))
}

func TestTranscriptPathTakesFlagAsGiven(t *testing.T) {
	path, e := goreach.TranscriptPath(t.Context(), "charlie.jsonl", nil, "", "")
	assert.FatalOnError(t, e)
	assert.String(t, "charlie.jsonl", path)
}
