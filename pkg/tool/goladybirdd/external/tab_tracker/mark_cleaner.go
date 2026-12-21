package tab_tracker

func (m *Tracker) MarkCleaner(context string) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.cleaners[context] = true
	delete(m.origins, context)
	delete(m.hosts, context)
}
