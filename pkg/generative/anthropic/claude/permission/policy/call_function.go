package policy

import (
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"mvdan.cc/sh/v3/syntax"
	"slices"
)

func (w *Walk) callFunction(
	name string,
	body *syntax.Stmt,
) bool {
	if slices.Contains(w.calling, name) {
		return w.block(constant.BlockerRecursion)
	}

	w.calling = append(w.calling, name)
	result := w.statement(body)
	w.calling = w.calling[:len(w.calling)-1]

	return result
}
