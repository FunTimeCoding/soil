package policy

import (
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"mvdan.cc/sh/v3/syntax"
	"slices"
)

func findTerminator(word *syntax.Word) bool {
	if len(word.Parts) == 1 {
		if l, okay := word.Parts[0].(*syntax.Lit); okay &&
			slices.Contains(constant.FindTerminators, l.Value) {
			return true
		}
	}

	value, okay := literal(word)

	return okay && slices.Contains(constant.FindTerminators, value)
}
