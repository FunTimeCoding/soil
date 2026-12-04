package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
)

func (e *Evaluator) Truth(x *expression.Expression) constant.Truth {
	return e.Value(x).Truth()
}
