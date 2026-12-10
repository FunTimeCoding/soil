package policy

import (
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"mvdan.cc/sh/v3/syntax"
)

func (w *Walk) direnvCommand(arguments []*syntax.Word) ([]*syntax.Word, bool) {
	if len(arguments) < 3 {
		return nil, false
	}

	verb, okay := literal(arguments[0])

	if !okay || verb != constant.DirenvExecute || !w.trusted(arguments[1]) {
		return nil, false
	}

	return arguments[2:], true
}
