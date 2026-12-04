package minion

import "github.com/funtimecoding/soil/pkg/salt/types/facts"

func New(
	identifier string,
	f *facts.Facts,
) *Minion {
	result := &Minion{
		Master:     f.Master,
		Identifier: identifier,
		Grains:     f.Grains[identifier],
		Collected:  f.Collected,
	}

	if pillar, answered := f.Pillar[identifier]; answered {
		result.Pillar = pillar
		result.PillarCollected = f.PillarCollected
	}

	return result
}
