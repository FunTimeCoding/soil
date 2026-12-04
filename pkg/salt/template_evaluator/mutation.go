package template_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func (e *Evaluator) mutation(x *expression.Expression) {
	for _, name := range mutatedNames(x) {
		e.mutated[name] = true
		e.expressions.Assign(name, value.NewKind(constant.ValueKindUnknown))
	}
}
