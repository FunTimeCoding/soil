package tab_tracker

import (
	"maps"
	"slices"
)

func (m *Tracker) Tracked() []string {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	result := slices.Collect(maps.Keys(m.origins))

	for v := range m.hosts {
		result = append(result, v)
	}

	for v := range m.cleaners {
		result = append(result, v)
	}

	slices.Sort(result)

	return slices.Compact(result)
}
