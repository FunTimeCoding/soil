package tab_tracker

func (m *Tracker) visit(
	context string,
	locator string,
	current bool,
) {
	origin, host := Origin(locator)

	if origin == "" {
		return
	}

	m.mutex.Lock()
	defer m.mutex.Unlock()

	if m.cleaners[context] {
		return
	}

	if m.origins[context] == nil {
		m.origins[context] = map[string]bool{}
	}

	m.origins[context][origin] = true

	if current {
		m.hosts[context] = host
	}
}
