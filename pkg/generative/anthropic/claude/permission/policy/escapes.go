package policy

import (
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"mvdan.cc/sh/v3/syntax"
	"slices"
)

func (w *Walk) escapes(
	name string,
	arguments []*syntax.Word,
) bool {
	if slices.Contains(constant.GlobSensitiveCommands, name) &&
		unquotedGlob(arguments) {
		return true
	}

	return name == constant.FindCommand && !w.findContained(arguments)
}
