package state_tree

import (
	"github.com/funtimecoding/soil/pkg/salt/types/facts"
	"github.com/funtimecoding/soil/pkg/salt/types/minion"
)

func (t *Tree) Target(snapshots []*facts.Facts) {
	for _, s := range snapshots {
		for identifier := range s.Grains {
			t.minions = append(t.minions, minion.New(identifier, s))
		}
	}
}
