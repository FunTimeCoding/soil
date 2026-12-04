package evaluation

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/guard"
)

func (v *Evaluation) guardTruth(g *guard.Guard) constant.Truth {
	switch g.Kind {
	case constant.GuardKindMacro:
		return constant.TruthUnknown
	case constant.GuardKindLoop:
		if g.Condition != nil {
			return v.recorded(v.Loops, g.Condition)
		}

		if len(g.Excluded) == 1 {
			return Negation(v.recorded(v.Loops, g.Excluded[0]))
		}

		return constant.TruthUnknown
	}

	result := constant.TruthTrue

	for _, x := range g.Excluded {
		result = Conjunction(result, Negation(v.recorded(v.Conditions, x)))
	}

	if g.Condition == nil {
		return result
	}

	return Conjunction(result, v.recorded(v.Conditions, g.Condition))
}
