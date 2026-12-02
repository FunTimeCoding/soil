package command_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/assert/fixture"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/salt/types/owned_report"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
)

func (s *Tester) Owned(
	root string,
	states ...string,
) *owned_report.Report {
	s.t.Helper()
	output, _, code := s.Run(
		append(
			append([]string{"owned"}, states...),
			"--directory",
			fixture.Path(systemConstant.SaltPath, root),
		)...,
	)
	assert.Integer(s.t, 0, code)
	var result owned_report.Report
	notation.MustDecode(output, &result, false)

	return &result
}
