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
	base := fixture.Path(systemConstant.SaltPath, root)
	head := filepath.Join(s.t.TempDir(), "head")
	system.CopyDirectory(base, head)
	change(head)
	arguments := []string{"compare", "--base", base, "--directory", head}

	return s.Run(append(arguments, extra...)...)
}
