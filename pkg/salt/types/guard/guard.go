package guard

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
)

type Guard struct {
	Kind      constant.GuardKind
	Condition *expression.Expression
	Excluded  []*expression.Expression
	Line      int
}
