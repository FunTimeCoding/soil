package command_tester

import (
	"github.com/funtimecoding/soil/pkg/assert/fixture"
	"github.com/funtimecoding/soil/pkg/system"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"path/filepath"
)

func (s *Tester) changedRun(
	root string,
	change func(string),
	extra ...string,
) (string, string, int) {
	s.t.Helper()
	before := fixture.Path(systemConstant.SaltPath, root)
	after := filepath.Join(s.t.TempDir(), "after")
	system.CopyDirectory(before, after)
	change(after)
	arguments := []string{"compare", "--before", before, "--directory", after}

	return s.Run(append(arguments, extra...)...)
}
