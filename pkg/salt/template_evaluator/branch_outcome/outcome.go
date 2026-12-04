package branch_outcome

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

type Outcome struct {
	Taken     constant.Truth
	Variables map[string]*value.Value
}
