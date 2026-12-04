package command_tester

import (
	"github.com/funtimecoding/soil/pkg/assert/fixture"
	"github.com/funtimecoding/soil/pkg/salt/types/compare_report"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
)

func (s *Tester) FactsCompare(
	root string,
	file string,
	old string,
	replacement string,
	deleted ...string,
) *compare_report.Report {
	s.t.Helper()

	return s.SnapshotsCompare(
		[]string{
			fixture.Path(systemConstant.SaltPath, "minion_facts", "first.json"),
		},
		root,
		file,
		old,
		replacement,
		deleted...,
	)
}
