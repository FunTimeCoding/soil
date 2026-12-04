package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func (e *Evaluator) dictionaryLiteral(x *expression.Expression) *value.Value {
	entries := map[string]*value.Value{}
	known := true

	for _, pair := range x.Operands {
		key := e.Value(pair.Operands[0])
		item := e.Value(pair.Operands[1])

		switch {
		case key.Kind == constant.ValueKindFailed:
			return key
		case item.Kind == constant.ValueKindFailed:
			return item
		case key.Kind != constant.ValueKindString:
			known = false
		default:
			entries[key.Text] = item
		}
	}

	if !known {
		return value.NewKind(constant.ValueKindUnknown)
	}

	return value.NewDictionary(entries, false, nil)
}
