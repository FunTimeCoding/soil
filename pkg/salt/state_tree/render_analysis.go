package state_tree

import (
	"cmp"
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/render_failure"
	"github.com/funtimecoding/soil/pkg/salt/types/silent_edge"
	"slices"
)

func (t *Tree) renderAnalysis(
	live map[string]bool,
) ([]*silent_edge.Edge, []*render_failure.Failure, []string) {
	c := t.coverage()
	rendered := c.Rendered
	firing := c.Firing
	failing := c.Failing
	silent := []*silent_edge.Edge{}
	fails := []*render_failure.Failure{}
	unrendered := map[string]bool{}

	for _, s := range sortedKeys(live) {
		if rendered[s] == 0 {
			unrendered[s] = true

			continue
		}

		for _, e := range t.edges[s] {
			if len(e.Guards) > 0 && !firing[e] && !t.firingTwin(s, e, firing) {
				silent = append(
					silent,
					silent_edge.New(
						s,
						constant.EdgeKindNames[e.Kind],
						e.Target,
						e.Line,
						rendered[s],
					),
				)
			}
		}

		if minions := failing[s]; len(minions) > 0 {
			slices.Sort(minions)
			fails = append(fails, render_failure.New(s, minions))
		}
	}

	slices.SortStableFunc(
		silent,
		func(a, b *silent_edge.Edge) int {
			return cmp.Or(
				cmp.Compare(a.State, b.State),
				cmp.Compare(a.Line, b.Line),
			)
		},
	)

	return silent, fails, sortedKeys(unrendered)
}
