package command_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/salt/types/compare_report"
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
	"strings"
)

func (s *Tester) SnapshotsCompare(
	snapshots []string,
	root string,
	file string,
	old string,
	replacement string,
	deleted ...string,
) *compare_report.Report {
	s.t.Helper()
	var extra []string

	for _, p := range snapshots {
		extra = append(extra, "--facts", p)
	}

	return s.compareChanged(
		root,
		func(after string) {
			path := filepath.Join(after, file)
			text := string(system.MustReadBytesUnsafe(path))
			assert.True(s.t, strings.Contains(text, old))
			system.SaveFile(path, strings.Replace(text, old, replacement, 1))

			for _, d := range deleted {
				system.RemoveFile(filepath.Join(after, d))
			}
		},
		extra...,
	)
}
