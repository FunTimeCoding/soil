package command_tester

import (
	"github.com/funtimecoding/soil/pkg/salt/types/compare_report"
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
)

func (s *Tester) Compare(
	root string,
	deleted ...string,
) *compare_report.Report {
	s.t.Helper()

	return s.compareChanged(
		root,
		func(after string) {
			for _, d := range deleted {
				system.RemoveFile(filepath.Join(after, d))
			}
		},
	)
}
