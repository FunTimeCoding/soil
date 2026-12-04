package evaluation

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
)

type Evaluation struct {
	Failure    constant.Truth
	Conditions map[*expression.Expression]constant.Truth
	Loops      map[*expression.Expression]constant.Truth
}
