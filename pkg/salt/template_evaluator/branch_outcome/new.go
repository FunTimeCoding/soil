package branch_outcome

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func New(
	taken constant.Truth,
	variables map[string]*value.Value,
) *Outcome {
	return &Outcome{Taken: taken, Variables: variables}
}
