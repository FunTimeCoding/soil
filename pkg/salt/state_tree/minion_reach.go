package state_tree

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/template_evaluator"
	"github.com/funtimecoding/soil/pkg/salt/types/evaluation"
	"github.com/funtimecoding/soil/pkg/salt/types/minion"
	"github.com/funtimecoding/soil/pkg/salt/types/top_entry"
)

func (t *Tree) minionReach(
	m *minion.Minion,
) (map[string]bool, map[string]*evaluation.Evaluation) {
	reach := map[string]bool{}
	evaluations := map[string]*evaluation.Evaluation{}
	var queue []string

	for _, e := range t.entriesWhere(isLive) {
		if t.entryTruth(e, m) == constant.TruthFalse {
			continue
		}

		static, patterns := roots([]*top_entry.Entry{e})
		queue = raisedReach(reach, queue, static)
		queue = raisedReach(reach, queue, t.matching(patterns))
	}

	for len(queue) > 0 {
		s := queue[0]
		queue = queue[1:]
		template := t.templates[s]

		if template == nil {
			continue
		}

		if evaluations[s] == nil {
			evaluations[s] = template_evaluator.New(m).Evaluate(template)
		}

		queue = raisedReach(reach, queue, t.linkTargets(s, evaluations[s]))
	}

	return reach, evaluations
}
