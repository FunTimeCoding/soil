package guard_evaluator

import (
	"github.com/funtimecoding/soil/pkg/salt/types/minion"
	"github.com/funtimecoding/soil/pkg/salt/types/value"
)

func New(m *minion.Minion) *Evaluator {
	return &Evaluator{
		grains:    partialDictionary(m.Grains, m.Collected),
		pillar:    partialDictionary(m.Pillar, m.PillarCollected),
		variables: map[string]*value.Value{},
	}
}
