package tab_tracker

func (m *Tracker) close(context string) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	if m.cleaners[context] {
		delete(m.cleaners, context)

		return
	}

	due := m.clock().Add(m.delay)

	for origin := range m.origins[context] {
		m.pending[origin] = due
	}

	delete(m.origins, context)
	delete(m.hosts, context)
}
