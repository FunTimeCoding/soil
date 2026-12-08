package index

import (
	goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"strings"
)

func (s *Snapshot) Reaches(pattern string) bool {
	prefix, subtree := strings.CutSuffix(
		pattern,
		goModConstant.RecursivePattern,
	)

	if !subtree {
		_, okay := s.graph.Nodes[pattern]

		return okay
	}

	for path := range s.graph.Nodes {
		if path == prefix || strings.HasPrefix(path, join.Empty(prefix, "/")) {
			return true
		}
	}

	return false
}
