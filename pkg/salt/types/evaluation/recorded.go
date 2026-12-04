package evaluation

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
)

func (v *Evaluation) recorded(
	answers map[*expression.Expression]constant.Truth,
	x *expression.Expression,
) constant.Truth {
	if t, found := answers[x]; found {
		return t
	}

	return constant.TruthFalse
}
