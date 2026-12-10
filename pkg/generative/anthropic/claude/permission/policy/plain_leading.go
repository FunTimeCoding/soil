package policy

import (
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"mvdan.cc/sh/v3/syntax"
	"strings"
)

func plainLeading(word *syntax.Word) bool {
	first, okay := word.Parts[0].(*syntax.Lit)

	return okay && first.Value != "" &&
		strings.ContainsRune(
			constant.PlainLeadingCharacters,
			rune(first.Value[0]),
		)
}
