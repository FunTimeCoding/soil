package monitor

func (m *Model) Close() {
	if m.supervisor != nil {
		m.supervisor.Close()
	}

	if m.monitor != nil {
		m.monitor.Close()
	}
}
