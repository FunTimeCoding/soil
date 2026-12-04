package state_tree

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/minion_key"
	"github.com/funtimecoding/soil/pkg/salt/types/render_coverage"
)

func (t *Tree) coverage() *render_coverage.Coverage {
	if t.renderCoverage != nil {
		return t.renderCoverage
	}

	result := render_coverage.New()

	for _, m := range t.minions {
		reach, evaluations := t.minionReach(m)
		result.Reach[minion_key.Key{Master: m.Master, Identifier: m.Identifier}] = reach

		for s := range reach {
			result.Rendered[s]++
			v := evaluations[s]

			if v == nil {
				continue
			}

			if v.Failure == constant.TruthTrue {
				result.Failing[s] = append(result.Failing[s], m.Identifier)
			}

			for _, e := range t.edges[s] {
				if len(e.Guards) > 0 && !result.Firing[e] &&
					v.Fires(e) != constant.TruthFalse {
					result.Firing[e] = true
				}
			}
		}
	}

	t.renderCoverage = result

	return result
}
