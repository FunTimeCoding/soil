package state_tree

import (
	"github.com/funtimecoding/soil/pkg/salt/types/analysis"
	"github.com/funtimecoding/soil/pkg/salt/types/render_failure"
	"github.com/funtimecoding/soil/pkg/salt/types/silent_edge"
	"github.com/funtimecoding/soil/pkg/salt/types/top_entry"
)

func (t *Tree) unrendered(
	result *analysis.Analysis,
	reached map[string]bool,
	possible map[string]bool,
) {
	if len(t.minions) == 0 {
		result.IdleEntries = []*top_entry.Entry{}
		result.NeverFires = []*silent_edge.Edge{}
		result.Fails = []*render_failure.Failure{}
		result.Unrendered = []string{}

		return
	}

	result.Renders = t.coverage().Reach
	result.IdleEntries, _ = t.idleEntries()
	result.NeverFires, result.Fails, result.Unrendered = t.renderAnalysis(
		stateUnion(reached, possible),
	)
}
