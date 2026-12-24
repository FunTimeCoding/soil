package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"testing"
	"time"
)

func TestReorderBySharedNameIsRefusedWithItsPaths(t *testing.T) {
	s := base.New(t)
	assert.NoError(
		t,
		s.Store.Store.UpsertSeed(
			t.Context(),
			"README",
			"alfa/README.md",
			"a",
			"a",
			time.Now(),
		),
	)
	assert.NoError(
		t,
		s.Store.Store.UpsertSeed(
			t.Context(),
			"README",
			"bravo/README.md",
			"b",
			"b",
			time.Now(),
		),
	)
	c := s.ContextServer.Connect(t)
	defer c.Close()
	assert.StringContains(
		t,
		"alfa/README.md, bravo/README.md",
		c.MustCallToolError(
			constant.ReorderSeed,
			map[string]any{constant.NameParameter: "README", "position": 1},
		),
	)
}

func TestReorderByPathMovesThatSeed(t *testing.T) {
	s := base.New(t)
	assert.NoError(
		t,
		s.Store.Store.UpsertSeed(
			t.Context(),
			"README",
			"alfa/README.md",
			"a",
			"a",
			time.Now(),
		),
	)
	assert.NoError(
		t,
		s.Store.Store.UpsertSeed(
			t.Context(),
			"README",
			"bravo/README.md",
			"b",
			"b",
			time.Now(),
		),
	)
	c := s.ContextServer.Connect(t)
	defer c.Close()
	c.MustCallTool(
		constant.ReorderSeed,
		map[string]any{
			constant.NameParameter: "bravo/README.md",
			"position":             1,
		},
	)
	seeds, e := s.Store.Store.Seeds(t.Context())
	assert.NoError(t, e)
	assert.String(t, "bravo/README.md", seeds[0].Path)
}
