package tab_map

import "slices"

func (m *Map) Due() []string {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	now := m.clock()
	var result []string

	for origin, due := range m.pending {
		if !due.After(now) {
			result = append(result, origin)
			delete(m.pending, origin)
		}
	}

	slices.Sort(result)

	return result
}
