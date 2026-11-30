package tab_map

func (m *Map) Cleaner(context string) bool {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	return m.cleaners[context]
}
