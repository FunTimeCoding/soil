package policy

import (
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"slices"
)

func (w *Walk) gitTrustedHere(literal []string, stripped []string) bool {
	leading := literal[1 : len(literal)-len(stripped)+1]

	if slices.Contains(leading, constant.DirectoryFlag) {
		return true
	}

	return w.base == w.origin || w.base != "" && w.inRepository(w.base)
}
