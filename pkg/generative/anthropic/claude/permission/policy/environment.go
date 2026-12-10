package policy

import (
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"mvdan.cc/sh/v3/syntax"
)

func (w *Walk) environment(arguments []*syntax.Word) bool {
	i := 0

	for i < len(arguments) {
		value, okay := literal(arguments[i])

		if !okay || value != constant.EnvUnsetOption {
			break
		}

		i += 2
	}

	return i < len(arguments) && w.invoke(arguments[i:])
}
