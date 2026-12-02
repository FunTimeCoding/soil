package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/unit/base"
	"testing"
	"time"
)

func TestReorderBySharedNameIsRefusedWithItsPaths(t *testing.T) {
	s := base.New(t)
	s.Store().UpsertSeed("README", "alfa/README.md", "a", "a", time.Now())
	s.Store().UpsertSeed("README", "bravo/README.md", "b", "b", time.Now())
	c := s.Served().Connect(t)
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
	s.Store().UpsertSeed("README", "alfa/README.md", "a", "a", time.Now())
	s.Store().UpsertSeed("README", "bravo/README.md", "b", "b", time.Now())
	c := s.Served().Connect(t)
	defer c.Close()
	c.MustCallTool(
		constant.ReorderSeed,
		map[string]any{
			constant.NameParameter: "bravo/README.md",
			"position":             1,
		},
	)
	assert.String(t, "bravo/README.md", s.Store().Seeds()[0].Path)
}
