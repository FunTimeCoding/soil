package model_context

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/unit/base"
	"path/filepath"
	"testing"
	"time"
)

func TestFreshLoadFailureIsAnsweredWithoutCapture(t *testing.T) {
	s := base.New(
		t,
		base.WithFixture("../../service/testdata/rename-function/src"),
	)
	system_tester.New(t).Write(
		s.Directory,
		"pkg/broken/broken.go",
		"package broken\n\nimport \"example/pkg/target\"\n\nfunc Broken() bool {\n\treturn target.IsGeneratedHeader(missing)\n}\n",
	)
	c := s.Served().Connect(t)
	c.MustCallTool(constant.UseModule, map[string]any{"module": "test"})
	assert.StringContains(
		t,
		"does not load: example/pkg/broken",
		c.MustCallToolError(
			constant.RenameSymbol,
			map[string]any{
				"package_path": "example/pkg/target",
				"old_name":     "IsGeneratedHeader",
				"new_name":     "IsGenerated",
			},
		),
	)
	assert.Count(t, 0, s.Reporter.Events())
}

func TestSettledLoadFailureIsCaptured(t *testing.T) {
	s := base.New(
		t,
		base.WithFixture("../../service/testdata/rename-function/src"),
	)
	o := system_tester.New(t)
	o.Write(
		s.Directory,
		"pkg/broken/broken.go",
		"package broken\n\nimport \"example/pkg/target\"\n\nfunc Broken() bool {\n\treturn target.IsGeneratedHeader(missing)\n}\n",
	)
	o.Age(filepath.Join(s.Directory, "pkg/broken"), time.Now().Add(-time.Hour))
	c := s.Served().Connect(t)
	c.MustCallTool(constant.UseModule, map[string]any{"module": "test"})
	c.MustCallToolError(
		constant.RenameSymbol,
		map[string]any{
			"package_path": "example/pkg/target",
			"old_name":     "IsGeneratedHeader",
			"new_name":     "IsGenerated",
		},
	)
	assert.Count(t, 1, s.Reporter.Events())
}
