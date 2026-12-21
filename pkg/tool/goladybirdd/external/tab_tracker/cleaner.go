package tab_tracker

func (m *Tracker) Cleaner(context string) bool {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	return m.cleaners[context]
}
