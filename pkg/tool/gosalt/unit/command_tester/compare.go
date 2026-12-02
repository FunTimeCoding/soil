package command_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/assert/fixture"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/salt/types/compare_report"
	"github.com/funtimecoding/soil/pkg/system"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"path/filepath"
)

func (s *Tester) Compare(deleted ...string) *compare_report.Report {
	s.t.Helper()
	before := fixture.Path(systemConstant.SaltPath, "dangling")
	after := filepath.Join(s.t.TempDir(), "after")
	system.CopyDirectory(before, after)

	for _, d := range deleted {
		system.RemoveFile(filepath.Join(after, d))
	}

	output, _, code := s.Run(
		"compare",
		"--before",
		before,
		"--directory",
		after,
	)
	assert.Integer(s.t, 0, code)
	var result compare_report.Report
	notation.MustDecode(output, &result, false)

	return &result
}
