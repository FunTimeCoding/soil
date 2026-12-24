package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/unit/base"
	"testing"
)

func TestTagInputStripsNotationArray(t *testing.T) {
	s := base.New(t)
	s.SeedMemory()
	result := s.Tools().MustCallTool(
		constant.TagMemory,
		map[string]any{
			constant.MemoryIdentifier: 1,
			constant.ReplaceAll:       `["build","go-conventions"]`,
		},
	)
	assert.StringContains(t, "Stripped", result)
	assert.StringContains(t, "saved as: build, go-conventions", result)
	m, e := s.Store().GetMemory(t.Context(), 1)
	assert.NoError(t, e)
	assert.Count(t, 2, m.Tags)
	assert.String(t, "build", m.Tags[0])
}

func TestTagInputStaysQuietWhenClean(t *testing.T) {
	s := base.New(t)
	s.SeedMemory()
	result := s.Tools().MustCallTool(
		constant.TagMemory,
		map[string]any{
			constant.MemoryIdentifier: 1,
			constant.ReplaceAll:       "build,go-conventions",
		},
	)
	assert.StringNotContains(t, "Stripped", result)
	m, e := s.Store().GetMemory(t.Context(), 1)
	assert.NoError(t, e)
	assert.Count(t, 2, m.Tags)
}
