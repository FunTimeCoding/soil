package evaluation

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
)

func New() *Evaluation {
	return &Evaluation{
		Failure:    constant.TruthFalse,
		Conditions: map[*expression.Expression]constant.Truth{},
		Loops:      map[*expression.Expression]constant.Truth{},
	}
}
