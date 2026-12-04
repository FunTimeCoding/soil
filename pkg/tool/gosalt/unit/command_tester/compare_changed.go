package command_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/salt/types/compare_report"
)

func (s *Tester) compareChanged(
	root string,
	change func(string),
	extra ...string,
) *compare_report.Report {
	s.t.Helper()
	output, _, code := s.changedRun(root, change, extra...)
	assert.Integer(s.t, 0, code)
	var result compare_report.Report
	notation.MustDecode(output, &result, false)

	return &result
}
