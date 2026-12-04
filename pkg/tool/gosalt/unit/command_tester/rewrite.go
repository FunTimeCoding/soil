package command_tester

import (
	"github.com/funtimecoding/soil/pkg/salt/types/compare_report"
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
)

func (s *Tester) Rewrite(
	root string,
	file string,
	content string,
) *compare_report.Report {
	s.t.Helper()

	return s.compareChanged(
		root,
		func(after string) {
			system.SaveFile(filepath.Join(after, file), content)
		},
	)
}
