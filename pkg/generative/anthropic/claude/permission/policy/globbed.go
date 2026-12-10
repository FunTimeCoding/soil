package policy

import (
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"mvdan.cc/sh/v3/syntax"
	"strings"
)

func globbed(word *syntax.Word) bool {
	for _, p := range word.Parts {
		l, okay := p.(*syntax.Lit)

		if okay && (strings.ContainsAny(l.Value, constant.GlobCharacters) ||
			braceList(l.Value)) {
			return true
		}
	}

	return false
}
