package base

import (
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"os"
	"path/filepath"
)

func (s *Stack) CloneCount() int {
	s.T.Helper()
	entries, e := os.ReadDir(
		filepath.Join(
			filepath.Dir(filepath.Clean(os.TempDir())),
			constant.ChromiumFixtureCloneParent,
			constant.ChromiumFixtureCloneDirectory,
		),
	)

	if os.IsNotExist(e) {
		return 0
	}

	if e != nil {
		s.T.Fatalf("read clones: %v", e)
	}

	return len(entries)
}
