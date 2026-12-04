package template_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/template_evaluator/branch_outcome"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
	"maps"
)

func mergedVariables(
	start map[string]*value.Value,
	outcomes []*branch_outcome.Outcome,
) map[string]*value.Value {
	var possible []*branch_outcome.Outcome

	for _, o := range outcomes {
		if o.Taken != constant.TruthFalse {
			possible = append(possible, o)
		}
	}

	if len(possible) == 0 {
		return start
	}

	result := maps.Clone(possible[0].Variables)

	for _, o := range possible[1:] {
		for name, v := range o.Variables {
			if !sameValue(result[name], v) {
				result[name] = value.NewKind(constant.ValueKindUnknown)
			}
		}

		for name := range result {
			if _, found := o.Variables[name]; !found {
				result[name] = value.NewKind(constant.ValueKindUnknown)
			}
		}
	}

	return result
}
