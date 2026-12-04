package evaluation

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/guard"
)

func (v *Evaluation) Holds(guards []*guard.Guard) constant.Truth {
	if v.Failure == constant.TruthTrue {
		return constant.TruthFailed
	}

	result := constant.TruthTrue

	for _, g := range guards {
		result = Conjunction(result, v.guardTruth(g))
	}

	if result == constant.TruthTrue && v.Failure == constant.TruthUnknown {
		return constant.TruthUnknown
	}

	return result
}
