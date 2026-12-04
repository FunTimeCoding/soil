package guard

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
)

func New(
	kind constant.GuardKind,
	condition *expression.Expression,
	excluded []*expression.Expression,
	line int,
) *Guard {
	return &Guard{
		Kind:      kind,
		Condition: condition,
		Excluded:  excluded,
		Line:      line,
	}
}
