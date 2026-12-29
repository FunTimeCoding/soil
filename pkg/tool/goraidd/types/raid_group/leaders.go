package raid_group

import (
	"maps"
	"slices"
)

func (g *Group) Leaders() []string {
	var accounts []string
	characters := map[string]map[string]int{}

	for _, f := range g.Fights {
		for _, account := range slices.Sorted(maps.Keys(f.Leaders)) {
			if characters[account] == nil {
				characters[account] = map[string]int{}
				accounts = append(accounts, account)
			}

			characters[account][f.Leaders[account]]++
		}
	}

	var result []string

	for _, account := range accounts {
		var chosen string

		for _, name := range slices.Sorted(maps.Keys(characters[account])) {
			if characters[account][name] > characters[account][chosen] {
				chosen = name
			}
		}

		result = append(result, chosen)
	}

	return result
}
