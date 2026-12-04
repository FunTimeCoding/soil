package evaluation

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/edge"
)

func (v *Evaluation) Fires(e *edge.Edge) constant.Truth {
	return v.Holds(e.Guards)
}
