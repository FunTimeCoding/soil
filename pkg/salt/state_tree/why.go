package state_tree

import (
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/chain"
	"github.com/funtimecoding/soil/pkg/salt/types/why_report"
)

func (t *Tree) Why(state string) (*why_report.Report, error) {
	if _, exists := t.states[state]; !exists {
		return nil, not_found.New("state", state)
	}

	reached, possible, _ := t.walk(t.entriesWhere(isLive))
	status := constant.StatusUnreached

	switch {
	case reached[state]:
		status = constant.StatusReached
	case possible[state]:
		status = constant.StatusPossible
	}

	var chains []*chain.Chain

	for _, e := range t.entries {
		states := t.shortestChain(e.State, state)

		if states == nil {
			continue
		}

		c := chain.New(e, states)

		if len(t.minions) > 0 {
			c.Idle = e.Live && !t.rendered(e)
			c.NeverFires = t.silentSteps(states, t.coverage())
			c.Fails = failingSteps(states, t.coverage())
		}

		chains = append(chains, c)
	}

	result := why_report.New(state, status, chains)

	if len(t.minions) > 0 {
		minions := t.coverage().Rendered[state]
		result.Minions = &minions
	}

	return result, nil
}
