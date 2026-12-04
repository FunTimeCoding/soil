package state_tree

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/target_match"
	"github.com/funtimecoding/soil/pkg/salt/template_evaluator"
	"github.com/funtimecoding/soil/pkg/salt/types/evaluation"
	"github.com/funtimecoding/soil/pkg/salt/types/minion"
	"github.com/funtimecoding/soil/pkg/salt/types/top_entry"
)

func (t *Tree) entryTruth(
	e *top_entry.Entry,
	m *minion.Minion,
) constant.Truth {
	match := target_match.Match(e.Match, e.Target, m)

	if match == constant.TruthFalse {
		return match
	}

	render, cached := t.topRenders[m]

	if !cached {
		render = template_evaluator.New(m).Evaluate(t.topTemplate)
		t.topRenders[m] = render
	}

	holds := render.Holds(e.Guards)

	if holds == constant.TruthFailed {
		return constant.TruthFalse
	}

	return evaluation.Conjunction(match, holds)
}
