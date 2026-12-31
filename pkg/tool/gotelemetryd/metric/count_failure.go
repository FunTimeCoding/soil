package metric

func (m *Metric) CountFailure() {
	m.failures.Inc()
}
