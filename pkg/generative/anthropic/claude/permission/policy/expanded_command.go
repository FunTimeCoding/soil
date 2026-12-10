package policy

import (
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"mvdan.cc/sh/v3/syntax"
	"strings"
)

func (w *Walk) expandedCommand(
	arguments []*syntax.Word,
) ([]*syntax.Word, bool) {
	if len(arguments) == 0 || len(arguments[0].Parts) != 1 {
		return nil, false
	}

	p, okay := arguments[0].Parts[0].(*syntax.ParamExp)

	if !okay {
		return nil, false
	}

	value, _ := w.parameter(p)

	if strings.Trim(value, constant.ExpandedCommandCharacters) != "" {
		return nil, false
	}

	var result []*syntax.Word

	for f := range strings.FieldsSeq(value) {
		result = append(
			result,
			&syntax.Word{Parts: []syntax.WordPart{&syntax.Lit{Value: f}}},
		)
	}

	if len(result) == 0 {
		return nil, false
	}

	return append(result, arguments[1:]...), true
}
