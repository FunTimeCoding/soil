package repository

import (
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"path"
	"strings"
)

func (r *Repository) siblingLiterals(directory string) []string {
	clean := path.Clean(directory)
	s, found := r.siblingOf(clean)

	if !found {
		s = clean
	}

	prefix := join.Empty(clean, stringsConstant.Slash)
	var result []string

	for _, f := range r.walkSibling(s).Files {
		if f != clean && !strings.HasPrefix(f, prefix) {
			continue
		}

		if content, present := r.siblingFile(s, f); present {
			result = append(result, content)
		}
	}

	return result
}
