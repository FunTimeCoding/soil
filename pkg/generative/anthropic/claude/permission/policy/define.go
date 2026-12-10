package policy

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"mvdan.cc/sh/v3/syntax"
)

func (w *Walk) define(x *syntax.FuncDecl) bool {
	name := x.Name.Value

	if w.shadows(name) {
		delete(w.functions, name)

		return w.block(fmt.Sprintf(constant.BlockerFunction, name))
	}

	w.functions[name] = x.Body

	return true
}
