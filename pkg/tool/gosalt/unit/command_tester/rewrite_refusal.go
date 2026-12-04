package command_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
)

func (s *Tester) RewriteRefusal(
	root string,
	file string,
	content string,
) string {
	s.t.Helper()
	output, message, code := s.changedRun(
		root,
		func(after string) {
			system.SaveFile(filepath.Join(after, file), content)
		},
	)
	assert.Integer(s.t, 1, code)
	assert.String(s.t, "", output)

	return message
}
