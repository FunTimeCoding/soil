package policy

import (
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"slices"
)

func (w *Walk) shadows(name string) bool {
	if slices.Contains(constant.ReservedFunctionNames, name) ||
		slices.Contains(constant.ImplicitCommands, name) ||
		slices.Contains(constant.Wrappers, name) {
		return true
	}

	for _, r := range w.rules {
		if len(r.Words) > 0 && r.Words[0] == name {
			return true
		}
	}

	return false
}
