package state_tree

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/evaluation"
	"regexp"
)

func (t *Tree) linkTargets(
	state string,
	v *evaluation.Evaluation,
) []string {
	var result []string

	for _, l := range t.links[state] {
		fires := v.Fires(l.Edge)

		if fires == constant.TruthFalse || fires == constant.TruthFailed {
			continue
		}

		if l.Pattern != nil {
			result = append(result, t.matching([]*regexp.Regexp{l.Pattern})...)

			continue
		}

		result = append(result, l.Target)
	}

	return result
}
