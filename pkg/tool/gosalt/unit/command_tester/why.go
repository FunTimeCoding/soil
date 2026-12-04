package command_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/assert/fixture"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/salt/types/why_report"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
)

func (s *Tester) Why(
	root string,
	state string,
	snapshots ...string,
) *why_report.Report {
	s.t.Helper()
	arguments := []string{
		"why",
		state,
		"--directory",
		fixture.Path(systemConstant.SaltPath, root),
	}

	for _, n := range snapshots {
		arguments = append(
			arguments,
			"--facts",
			fixture.Path(systemConstant.SaltPath, "minion_facts", n),
		)
	}

	output, _, code := s.Run(arguments...)
	assert.Integer(s.t, 0, code)
	var result why_report.Report
	notation.MustDecode(output, &result, false)

	return &result
}
